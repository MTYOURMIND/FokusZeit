package main

import (
	"context"
	"crypto/subtle"
	"embed"
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed web/*
var webFiles embed.FS

const appVersion = "1.4.6"

type runtimeInfo struct {
	URL        string `json:"url"`
	Token      string `json:"token"`
	PID        int    `json:"pid"`
	Version    string `json:"version,omitempty"`
	Executable string `json:"executable,omitempty"`
}
type appServer struct {
	engine           *Engine
	token            string
	origin           string
	appURL           string
	dataDir          string
	stop             chan struct{}
	stopOnce         sync.Once
	clientsMu        sync.Mutex
	clients          int
	everConnected    bool
	lastDisconnected time.Time
	lastContact      time.Time
	pausedForClose   bool
	headless         bool
	windowsMu        sync.Mutex
	windows          map[string]WindowResult
}

func main() {
	if err := run(); err != nil {
		alertError(err.Error())
		os.Exit(1)
	}
}

func run() error {
	headless := flag.Bool("headless", false, "Server ohne Fenster starten (Entwicklung)")
	dataOverride := flag.String("data-dir", "", "Alternativer Datenordner")
	flag.Parse()
	dataDir := *dataOverride
	if dataDir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		dataDir = filepath.Join(base, "FokusZeit")
	}
	dataDir, err := filepath.Abs(dataDir)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dataDir, 0700); err != nil {
		return fmt.Errorf("Datenordner konnte nicht angelegt werden: %w", err)
	}
	unlock, acquired, err := appLock(dataDir)
	if err != nil {
		return err
	}
	if !acquired {
		return reopenExisting(dataDir)
	}
	defer unlock()
	engine, err := NewEngine(dataDir)
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("Das lokale App-Fenster konnte nicht vorbereitet werden: %w", err)
	}
	defer listener.Close()
	origin := "http://" + listener.Addr().String()
	a := &appServer{engine: engine, token: randomID(), origin: origin, dataDir: dataDir, stop: make(chan struct{}), lastContact: time.Now(), headless: *headless}
	a.appURL = origin + "/?token=" + url.QueryEscape(a.token)
	executable, _ := os.Executable()
	info, _ := json.Marshal(runtimeInfo{URL: origin, Token: a.token, PID: os.Getpid(), Version: appVersion, Executable: executable})
	runtimePath := filepath.Join(dataDir, "runtime.json")
	if err = writeAtomic(runtimePath, info); err != nil {
		return fmt.Errorf("App-Start konnte nicht gespeichert werden: %w", err)
	}
	defer os.Remove(runtimePath)
	server := &http.Server{Handler: a.routes(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, IdleTimeout: 75 * time.Second, MaxHeaderBytes: 16 << 10}
	serverError := make(chan error, 1)
	go func() {
		err := server.Serve(listener)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverError <- err
		}
	}()
	stopPower := onPowerEvent(func() {
		_ = engine.PauseForSystem("Dein Timer wurde beim Sperren, Energiesparen oder Beenden sicher pausiert.")
	})
	defer stopPower()
	startAutoUpdate(a)
	if *headless {
		fmt.Println(a.appURL)
	} else if err = launchDesktop(a.appURL, dataDir); err != nil {
		server.Close()
		return err
	}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt)
	defer signal.Stop(signals)
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
loop:
	for {
		select {
		case now := <-ticker.C:
			_ = engine.TickCurrent()
			if !a.headless {
				a.clientsMu.Lock()
				count, ever, disconnected, contact, paused := a.clients, a.everConnected, a.lastDisconnected, a.lastContact, a.pausedForClose
				if ever && count == 0 && !paused && now.Sub(disconnected) > 1500*time.Millisecond {
					a.pausedForClose = true
				}
				a.clientsMu.Unlock()
				if ever && count == 0 && !paused && now.Sub(disconnected) > 1500*time.Millisecond {
					_ = engine.PauseForSystem("Das Fenster wurde geschlossen. Dein Timer bleibt pausiert gespeichert.")
				}
				if ever && count == 0 && now.Sub(disconnected) > 30*time.Second && now.Sub(contact) > 25*time.Second {
					break loop
				}
				if !ever && now.Sub(contact) > 3*time.Minute {
					_ = engine.PauseForSystem("Das App-Fenster ist nicht mehr verbunden.")
					break loop
				}
			}
		case <-a.stop:
			break loop
		case <-signals:
			break loop
		case err := <-serverError:
			_ = engine.PauseForSystem("Die App wurde angehalten.")
			return err
		}
	}
	a.stopOnce.Do(func() { close(a.stop) })
	_, pauseErr := engine.Action(ActionRequest{Action: "pause"})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = server.Shutdown(ctx)
	return pauseErr
}

func reopenExisting(dataDir string) error {
	for attempt := 0; attempt < 10; attempt++ {
		b, err := os.ReadFile(filepath.Join(dataDir, "runtime.json"))
		var info runtimeInfo
		if err == nil && json.Unmarshal(b, &info) == nil && strings.HasPrefix(info.URL, "http://127.0.0.1:") && len(info.Token) == 48 {
			if info.Version != appVersion {
				return errors.New("Es läuft noch eine ältere FokusZeit-Version. Bitte das bisherige App-Fenster schließen, etwa 30 Sekunden warten und die neue Version erneut öffnen. Dein gespeicherter Lernstand bleibt erhalten.")
			}
			req, _ := http.NewRequest(http.MethodPost, info.URL+"/api/open", nil)
			req.Header.Set("X-Fokus-Token", info.Token)
			client := http.Client{Timeout: 2 * time.Second}
			response, err := client.Do(req)
			if err == nil {
				response.Body.Close()
				if response.StatusCode == http.StatusOK {
					return nil
				}
			}
		}
		time.Sleep(150 * time.Millisecond)
	}
	return errors.New("FokusZeit ist bereits geöffnet oder startet noch. Bitte das vorhandene Fenster öffnen und es bei Bedarf schließen.")
}

func (a *appServer) authenticate(w http.ResponseWriter, r *http.Request) bool {
	if r.Host != strings.TrimPrefix(a.origin, "http://") {
		http.Error(w, "Ungültiger Host.", http.StatusForbidden)
		return false
	}
	token := r.Header.Get("X-Fokus-Token")
	if token == "" {
		token = r.URL.Query().Get("token")
	}
	if subtle.ConstantTimeCompare([]byte(token), []byte(a.token)) != 1 {
		http.Error(w, "Bitte FokusZeit.exe erneut öffnen.", http.StatusForbidden)
		return false
	}
	if origin := r.Header.Get("Origin"); origin != "" && origin != a.origin {
		http.Error(w, "Fremde Herkunft ist nicht erlaubt.", http.StatusForbidden)
		return false
	}
	a.clientsMu.Lock()
	a.lastContact = time.Now()
	a.clientsMu.Unlock()
	return true
}
func method(w http.ResponseWriter, r *http.Request, allowed string) bool {
	if r.Method != allowed {
		w.Header().Set("Allow", allowed)
		http.Error(w, "Methode nicht erlaubt.", http.StatusMethodNotAllowed)
		return false
	}
	return true
}
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func (a *appServer) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") || !a.authenticate(w, r) {
			return
		}
		writeJSON(w, 200, a.engine.Snapshot())
	})
	mux.HandleFunc("/api/action", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") || !a.authenticate(w, r) {
			return
		}
		defer r.Body.Close()
		var request ActionRequest
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxStateBytes))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&request); err != nil {
			writeJSON(w, 400, map[string]string{"error": "Die Anfrage ist ungültig oder zu groß."})
			return
		}
		var extra any
		if decoder.Decode(&extra) != io.EOF {
			writeJSON(w, 400, map[string]string{"error": "Die Anfrage enthält unerwartete Daten."})
			return
		}
		response, err := a.engine.Action(request)
		if err != nil {
			status := 400
			if response.SaveError != "" {
				status = 500
			}
			writeJSON(w, status, struct {
				Response
				Error string `json:"error"`
			}{response, err.Error()})
			return
		}
		writeJSON(w, 200, response)
	})
	mux.HandleFunc("/api/heartbeat", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") || !a.authenticate(w, r) {
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/api/events", a.events)
	mux.HandleFunc("/api/window", a.windowAPI)
	mux.HandleFunc("/api/quit", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") || !a.authenticate(w, r) {
			return
		}
		response, err := a.engine.Action(ActionRequest{Action: "pause"})
		if err != nil {
			writeJSON(w, 500, struct {
				Response
				Error string `json:"error"`
			}{response, err.Error()})
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true, "saved": true})
		// The UI receives the successful disk commit before its local connection
		// is closed. No quit is scheduled if saving failed.
		go func() {
			time.Sleep(200 * time.Millisecond)
			closeDesktopWindows()
			a.stopOnce.Do(func() { close(a.stop) })
		}()
	})
	mux.HandleFunc("/api/export", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") || !a.authenticate(w, r) {
			return
		}
		s := a.engine.Snapshot().State
		s.Timer.Running = false
		w.Header().Set("Content-Disposition", `attachment; filename="FokusZeit-Sicherung-`+time.Now().Format("2006-01-02")+`.json"`)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		_ = enc.Encode(s)
	})
	mux.HandleFunc("/api/history.csv", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") || !a.authenticate(w, r) {
			return
		}
		w.Header().Set("Content-Disposition", `attachment; filename="FokusZeit-Lernverlauf.csv"`)
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		_, _ = io.WriteString(w, "\xef\xbb\xbf")
		writer := csv.NewWriter(w)
		writer.Comma = ';'
		writer.UseCRLF = true
		_ = writer.Write([]string{"Beginn", "Ende", "Thema", "Modus", "Lernzeit (Minuten)", "Status"})
		for _, s := range a.engine.Snapshot().State.History {
			mode := map[string]string{"countdown": "Timer", "stopwatch": "Stoppuhr", "pomodoro": "Pomodoro"}[s.Mode]
			status := map[string]string{"completed": "Abgeschlossen", "finished": "Beendet", "reset": "Zurückgesetzt"}[s.Status]
			_ = writer.Write([]string{s.StartedAt, s.EndedAt, csvSafe(s.Subject), mode, strings.ReplaceAll(strconv.FormatFloat(float64(s.FocusMs)/60000, 'f', 2, 64), ".", ","), status})
		}
		writer.Flush()
	})
	mux.HandleFunc("/api/open", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") || !a.authenticate(w, r) {
			return
		}
		if a.headless {
			writeJSON(w, 200, map[string]bool{"ok": true})
			return
		}
		if err := launchDesktop(a.appURL, a.dataDir); err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	})
	assets, _ := fs.Sub(webFiles, "web")
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" && r.Method != "HEAD" {
			http.Error(w, "Methode nicht erlaubt.", 405)
			return
		}
		if r.URL.Path == "/" {
			if !a.authenticate(w, r) {
				return
			}
			b, err := fs.ReadFile(assets, "index.html")
			if err != nil {
				http.Error(w, "Oberfläche nicht verfügbar.", 500)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(b)
			return
		}
		name := strings.TrimPrefix(r.URL.Path, "/")
		if name != "app.css" && name != "app.js" && name != "locale.js" && name != "favicon-v146.ico" && name != "icon-v146-16.png" && name != "icon-v146-20.png" && name != "icon-v146-24.png" && name != "icon-v146-32.png" && name != "icon-v146-40.png" && name != "icon-v146-48.png" && name != "icon-v146-256.png" {
			http.NotFound(w, r)
			return
		}
		http.FileServer(http.FS(assets)).ServeHTTP(w, r)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; font-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		mux.ServeHTTP(w, r)
	})
}
func csvSafe(value string) string {
	trimmed := strings.TrimLeft(value, " \t\r\n")
	if len(trimmed) > 0 && strings.ContainsRune("=+-@", rune(trimmed[0])) {
		return "'" + value
	}
	return value
}

func (a *appServer) events(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "GET") || !a.authenticate(w, r) {
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Verbindung nicht unterstützt.", 500)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Connection", "keep-alive")
	a.clientsMu.Lock()
	a.clients++
	a.everConnected = true
	a.pausedForClose = false
	a.clientsMu.Unlock()
	defer func() {
		a.clientsMu.Lock()
		a.clients--
		lastWindow := a.clients == 0
		if a.clients == 0 {
			a.lastDisconnected = time.Now()
			a.pausedForClose = true
		}
		a.clientsMu.Unlock()
		if lastWindow {
			_ = a.engine.PauseForSystem("Das Fenster wurde geschlossen oder neu geladen. Dein Timer bleibt pausiert gespeichert.")
		}
	}()
	_, _ = io.WriteString(w, "event: ready\ndata: {}\n\n")
	flusher.Flush()
	initial := a.engine.Snapshot()
	lastEvent, lastWarning, lastError, lastRunning := initial.EventSeq, initial.Warning, initial.SaveError, initial.State.Timer.Running
	lastKeepalive := time.Now()
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-a.stop:
			return
		case now := <-ticker.C:
			current := a.engine.Snapshot()
			if current.EventSeq != lastEvent || current.Warning != lastWarning || current.SaveError != lastError || current.State.Timer.Running != lastRunning {
				payload, _ := json.Marshal(current)
				if _, err := fmt.Fprintf(w, "event: state\ndata: %s\n\n", payload); err != nil {
					return
				}
				flusher.Flush()
				lastEvent, lastWarning, lastError, lastRunning = current.EventSeq, current.Warning, current.SaveError, current.State.Timer.Running
				lastKeepalive = now
			} else if now.Sub(lastKeepalive) >= 10*time.Second {
				if _, err := io.WriteString(w, ": verbunden\n\n"); err != nil {
					return
				}
				flusher.Flush()
				lastKeepalive = now
			}
		}
	}
}

// Keep the standard log quiet during normal desktop use. Errors reach the UI.
func init() { log.SetOutput(io.Discard) }
