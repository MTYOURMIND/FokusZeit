package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const stateVersion = 1
const maxStateBytes = 16 << 20

type Timer struct {
	ID             string `json:"id"`
	Mode           string `json:"mode"`
	Phase          string `json:"phase"`
	DurationMs     int64  `json:"durationMs"`
	ElapsedMs      int64  `json:"elapsedMs"`
	Running        bool   `json:"running"`
	Round          int    `json:"round"`
	CompletedFocus int    `json:"completedFocus"`
	Subject        string `json:"subject"`
	StartedAt      string `json:"startedAt"`
	Completed      bool   `json:"completed"`
	Archived       bool   `json:"archived"`
}

type Settings struct {
	CountdownMinutes  int    `json:"countdownMinutes"`
	FocusMinutes      int    `json:"focusMinutes"`
	ShortBreakMinutes int    `json:"shortBreakMinutes"`
	LongBreakMinutes  int    `json:"longBreakMinutes"`
	Rounds            int    `json:"rounds"`
	DailyGoalMinutes  int    `json:"dailyGoalMinutes"`
	Sound             bool   `json:"sound"`
	Volume            int    `json:"volume"`
	Theme             string `json:"theme"`
	Language          string `json:"language,omitempty"`
	AutoLaunch        bool   `json:"autoLaunch,omitempty"`
	AutoStartBreaks   bool   `json:"autoStartBreaks"`
	AutoStartFocus    bool   `json:"autoStartFocus"`
}

type Task struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Done        bool   `json:"done"`
	CreatedAt   string `json:"createdAt,omitempty"`
	DueAt       string `json:"dueAt,omitempty"`
	CompletedAt string `json:"completedAt,omitempty"`
	Note        string `json:"note,omitempty"`
	Priority    string `json:"priority,omitempty"`
}
type Session struct {
	ID        string `json:"id"`
	Subject   string `json:"subject"`
	Mode      string `json:"mode"`
	StartedAt string `json:"startedAt"`
	EndedAt   string `json:"endedAt"`
	FocusMs   int64  `json:"focusMs"`
	Status    string `json:"status"`
}
type State struct {
	Version   int              `json:"version"`
	DeviceID  string           `json:"deviceId,omitempty"`
	Revision  uint64           `json:"revision"`
	Timer     Timer            `json:"timer"`
	Settings  Settings         `json:"settings"`
	Tasks     []Task           `json:"tasks"`
	Notes     string           `json:"notes"`
	History   []Session        `json:"history"`
	Daily     map[string]int64 `json:"daily"`
	Subjects  []string         `json:"subjects"`
	UpdatedAt string           `json:"updatedAt"`
}
type Response struct {
	State            State  `json:"state"`
	SavedAt          string `json:"savedAt"`
	Warning          string `json:"warning,omitempty"`
	SaveError        string `json:"saveError,omitempty"`
	Now              string `json:"now"`
	TimerSampleAgeMs int64  `json:"timerSampleAgeMs,omitempty"`
	EventSeq         int64  `json:"eventSeq"`
	ResetChallenge   string `json:"resetChallenge,omitempty"`
	ImportChallenge  string `json:"importChallenge,omitempty"`
}
type ActionRequest struct {
	Action    string    `json:"action"`
	Mode      string    `json:"mode,omitempty"`
	Minutes   int       `json:"minutes,omitempty"`
	Subject   string    `json:"subject,omitempty"`
	Settings  *Settings `json:"settings,omitempty"`
	Title     string    `json:"title,omitempty"`
	DueAt     string    `json:"dueAt,omitempty"`
	Note      string    `json:"note,omitempty"`
	Priority  string    `json:"priority,omitempty"`
	ID        string    `json:"id,omitempty"`
	Notes     string    `json:"notes,omitempty"`
	Challenge string    `json:"challenge,omitempty"`
	Intent    string    `json:"intent,omitempty"`
	ClientID  string    `json:"clientId,omitempty"`
	Backup    *State    `json:"backup,omitempty"`
}
type diskEnvelope struct {
	Format   string          `json:"format"`
	Checksum string          `json:"checksum"`
	Payload  json.RawMessage `json:"state"`
}
type Engine struct {
	mu              sync.Mutex
	state           State
	dir             string
	now             func() time.Time
	lastTick        time.Time
	lastSave        time.Time
	savedAt         string
	warning         string
	saveErr         string
	dirty           bool
	eventSeq        int64
	resetChallenge  string
	resetIntent     string
	resetTargetMode string
	resetExpires    time.Time
	importChallenge string
	importExpires   time.Time
	importState     *State
}

func randomID() string {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		panic("Zufallsquelle nicht verfügbar: " + err.Error())
	}
	return hex.EncodeToString(b)
}
func stamp(t time.Time) string { return t.Format(time.RFC3339Nano) }
func defaultState() State {
	s := State{Version: stateVersion, Settings: Settings{CountdownMinutes: 50, FocusMinutes: 25, ShortBreakMinutes: 5, LongBreakMinutes: 15, Rounds: 4, DailyGoalMinutes: 120, Sound: true, Volume: 55, Theme: "light"}, Tasks: []Task{}, History: []Session{}, Daily: map[string]int64{}, Subjects: []string{"Study"}}
	s.DeviceID = "FZ-" + strings.ToUpper(randomID()[:16])
	s.Settings.Language = "en"
	s.Timer = freshTimer("countdown", "Study", s.Settings)
	return s
}
func freshTimer(mode, subject string, settings Settings) Timer {
	d := int64(settings.CountdownMinutes) * 60000
	if mode == "pomodoro" {
		d = int64(settings.FocusMinutes) * 60000
	}
	if mode == "stopwatch" {
		d = 0
	}
	return Timer{ID: randomID(), Mode: mode, Phase: "focus", DurationMs: d, Round: 1, Subject: subject}
}

func validateSettings(s Settings) error {
	if s.CountdownMinutes < 1 || s.CountdownMinutes > 1440 {
		return errors.New("Die Timerdauer muss zwischen 1 und 1440 Minuten liegen.")
	}
	if s.FocusMinutes < 1 || s.FocusMinutes > 240 || s.ShortBreakMinutes < 1 || s.ShortBreakMinutes > 120 || s.LongBreakMinutes < 1 || s.LongBreakMinutes > 240 {
		return errors.New("Bitte gültige Lern- und Pausenzeiten eintragen.")
	}
	if s.Rounds < 2 || s.Rounds > 12 {
		return errors.New("Die Anzahl der Runden muss zwischen 2 und 12 liegen.")
	}
	if s.DailyGoalMinutes < 1 || s.DailyGoalMinutes > 1440 || s.Volume < 0 || s.Volume > 100 {
		return errors.New("Bitte ein gültiges Tagesziel und eine Lautstärke von 0 bis 100 wählen.")
	}
	if s.Language != "" && s.Language != "de" && s.Language != "tr" && s.Language != "en" && s.Language != "fr" && s.Language != "es" && s.Language != "it" {
		return errors.New("Ungültige Sprache.")
	}
	if s.Theme != "light" && s.Theme != "dark" && s.Theme != "system" {
		return errors.New("Unbekanntes Farbschema.")
	}
	return nil
}
func validateState(s State) error {
	if s.Version != stateVersion {
		return errors.New("Diese Sicherung hat eine nicht unterstützte Version.")
	}
	if err := validateSettings(s.Settings); err != nil {
		return err
	}
	t := s.Timer
	if t.Mode != "countdown" && t.Mode != "stopwatch" && t.Mode != "pomodoro" {
		return errors.New("Ungültiger Timer-Modus.")
	}
	if t.Phase != "focus" && t.Phase != "short_break" && t.Phase != "long_break" {
		return errors.New("Ungültige Timer-Phase.")
	}
	if t.Mode != "pomodoro" && t.Phase != "focus" {
		return errors.New("Ungültige Pause außerhalb von Pomodoro.")
	}
	if t.ElapsedMs < 0 || t.ElapsedMs > 3650*24*60*60*1000 || t.DurationMs < 0 || t.DurationMs > 1440*60000 || (t.Mode != "stopwatch" && (t.DurationMs == 0 || t.ElapsedMs > t.DurationMs)) {
		return errors.New("Ungültiger Zeitstand.")
	}
	if t.Round < 1 || t.Round > 12 || t.CompletedFocus < 0 || t.CompletedFocus > 10000000 || strings.TrimSpace(t.Subject) == "" || len(t.Subject) > 400 || t.ID == "" || len(t.ID) > 200 {
		return errors.New("Ungültige Sitzungsdaten.")
	}
	if t.Completed && t.Mode != "stopwatch" && t.ElapsedMs != t.DurationMs {
		return errors.New("Abgeschlossene Sitzung hat einen ungültigen Zeitstand.")
	}
	if t.Mode == "stopwatch" && (t.Completed || t.DurationMs != 0) {
		return errors.New("Ungültiger Stoppuhr-Stand.")
	}
	if t.Running && t.Completed {
		return errors.New("Ein abgeschlossener Timer darf nicht laufen.")
	}
	if t.Archived && (!t.Completed || t.Phase != "focus") {
		return errors.New("Ungültiger Archivierungsstand.")
	}
	if t.StartedAt != "" {
		if _, err := time.Parse(time.RFC3339Nano, t.StartedAt); err != nil {
			return errors.New("Ungültiger Startzeitpunkt.")
		}
	}
	if (t.ElapsedMs > 0 || t.Running) && t.StartedAt == "" {
		return errors.New("Der Startzeitpunkt dieser Einheit fehlt.")
	}
	if len(s.Tasks) > 5000 || len(s.History) > 100000 || len(s.Subjects) > 1000 || len(s.Notes) > 500000 || len(s.Daily) > 50000 {
		return errors.New("Die Sicherung überschreitet die zulässige Größe.")
	}
	seenTasks := map[string]bool{}
	for _, task := range s.Tasks {
		if len(task.ID) == 0 || len(task.ID) > 200 || seenTasks[task.ID] || len(task.Title) > 2000 || len(task.Note) > 8000 {
			return errors.New("Ungültige Aufgabe.")
		}
		if task.CreatedAt != "" {
			if _, err := time.Parse(time.RFC3339Nano, task.CreatedAt); err != nil {
				return errors.New("Ungültiges Erstellungsdatum.")
			}
		}
		if task.CompletedAt != "" {
			if _, err := time.Parse(time.RFC3339Nano, task.CompletedAt); err != nil {
				return errors.New("Ungültiges Abschlussdatum.")
			}
		}
		if task.DueAt != "" {
			if _, err := time.Parse(time.RFC3339, task.DueAt); err != nil {
				return errors.New("Ungültige Deadline.")
			}
		}
		if task.Priority != "" && task.Priority != "low" && task.Priority != "normal" && task.Priority != "high" {
			return errors.New("Ungültige Priorität.")
		}
		seenTasks[task.ID] = true
	}
	for day, value := range s.Daily {
		if _, err := time.Parse("2006-01-02", day); err != nil || value < 0 || value > 27*3600000 {
			return errors.New("Ungültige Tagesstatistik.")
		}
	}
	seenSessions := map[string]bool{}
	for _, h := range s.History {
		if h.FocusMs <= 0 || h.FocusMs > 3650*24*60*60*1000 || strings.TrimSpace(h.Subject) == "" || len(h.Subject) > 400 || h.ID == "" || len(h.ID) > 200 || seenSessions[h.ID] {
			return errors.New("Ungültiger Verlauf.")
		}
		if h.Mode != "countdown" && h.Mode != "stopwatch" && h.Mode != "pomodoro" {
			return errors.New("Ungültiger Modus im Verlauf.")
		}
		if h.Status != "completed" && h.Status != "finished" && h.Status != "reset" {
			return errors.New("Ungültiger Status im Verlauf.")
		}
		if _, err := time.Parse(time.RFC3339Nano, h.StartedAt); err != nil {
			return errors.New("Ungültiger Startzeitpunkt im Verlauf.")
		}
		if _, err := time.Parse(time.RFC3339Nano, h.EndedAt); err != nil {
			return errors.New("Ungültiger Endzeitpunkt im Verlauf.")
		}
		seenSessions[h.ID] = true
	}
	for _, subject := range s.Subjects {
		if strings.TrimSpace(subject) == "" || len(subject) > 400 {
			return errors.New("Ungültiges Thema.")
		}
	}
	if t.Completed && t.Phase == "focus" && (!t.Archived || !seenSessions[t.ID]) {
		return errors.New("Der Verlauf dieser abgeschlossenen Einheit fehlt.")
	}
	return nil
}
func readDisk(path string) (State, error) {
	var state State
	fi, err := os.Stat(path)
	if err != nil {
		return state, err
	}
	if fi.Size() > maxStateBytes {
		return state, errors.New("Speicherdatei zu groß")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return state, err
	}
	var env diskEnvelope
	if err = json.Unmarshal(b, &env); err != nil {
		return state, err
	}
	if env.Format != "FokusZeit/1" {
		return state, errors.New("Speicherformat nicht erkannt")
	}
	sum := sha256.Sum256(env.Payload)
	if env.Checksum != hex.EncodeToString(sum[:]) {
		return state, errors.New("Prüfsumme stimmt nicht")
	}
	if err = json.Unmarshal(env.Payload, &state); err != nil {
		return state, err
	}
	return state, validateState(state)
}
func NewEngine(dir string) (*Engine, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	e := &Engine{dir: dir, now: time.Now}
	var found, present bool
	var problems []string
	for i, name := range []string{"state.json", "state.backup.json"} {
		s, err := readDisk(filepath.Join(dir, name))
		if err == nil {
			e.state = s
			found = true
			if i > 0 {
				e.warning = "Die Hauptdatei war nicht lesbar. Dein Stand wurde aus der Sicherung wiederhergestellt."
			}
			break
		}
		if !errors.Is(err, os.ErrNotExist) {
			present = true
			problems = append(problems, name+": "+err.Error())
		}
	}
	if !found && present {
		return nil, fmt.Errorf("Deine gespeicherten Daten konnten nicht sicher gelesen werden. Es wurde nichts überschrieben. Datenordner: %s. Details: %s", dir, strings.Join(problems, "; "))
	}
	if !found {
		e.state = defaultState()
	}
	if e.state.DeviceID == "" {
		e.state.DeviceID = "FZ-" + strings.ToUpper(randomID()[:16])
	}
	if e.state.Settings.Language == "" {
		e.state.Settings.Language = "en"
	}
	if e.state.Timer.Running {
		e.warning = "Dein letzter Stand wurde wiederhergestellt und pausiert. Die Zeit bei geschlossener App wurde nicht mitgezählt."
	}
	e.state.Timer.Running = false
	if e.state.Daily == nil {
		e.state.Daily = map[string]int64{}
	}
	if e.state.Tasks == nil {
		e.state.Tasks = []Task{}
	}
	if e.state.History == nil {
		e.state.History = []Session{}
	}
	if len(e.state.Subjects) == 0 {
		e.state.Subjects = []string{"Study"}
	}
	e.lastTick = e.now()
	if err := e.saveLocked(); err != nil {
		return nil, err
	}
	return e, nil
}
func writeAtomic(path string, content []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".fokuszeit-*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err = f.Chmod(0600); err != nil {
		f.Close()
		return err
	}
	if _, err = f.Write(content); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return atomicReplace(tmp, path)
}
func (e *Engine) saveLocked() error {
	now := e.now()
	e.state.Revision++
	e.state.UpdatedAt = stamp(now)
	raw, err := json.Marshal(e.state)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(raw)
	b, err := json.Marshal(diskEnvelope{Format: "FokusZeit/1", Checksum: hex.EncodeToString(sum[:]), Payload: raw})
	if err != nil {
		return err
	}
	if err = writeAtomic(filepath.Join(e.dir, "state.json"), b); err != nil {
		e.state.Timer.Running = false
		e.dirty = true
		e.saveErr = "Speichern fehlgeschlagen. Der Timer wurde pausiert. Bitte Speicherplatz und Schreibrechte prüfen. " + err.Error()
		return errors.New(e.saveErr)
	}
	e.savedAt = stamp(now)
	e.lastSave = now
	e.dirty = false
	e.saveErr = ""
	if err = writeAtomic(filepath.Join(e.dir, "state.backup.json"), b); err != nil {
		e.warning = "Dein Stand ist gespeichert, aber die zusätzliche Sicherung konnte nicht aktualisiert werden: " + err.Error()
	}
	return nil
}
func cloneState(s State) State {
	b, _ := json.Marshal(s)
	var c State
	_ = json.Unmarshal(b, &c)
	return c
}
func (e *Engine) responseLocked() Response {
	now := e.now()
	var sampleAgeMs int64
	if e.state.Timer.Running {
		age := now.Sub(e.lastTick)
		if age >= 0 && age <= 10*time.Second {
			sampleAgeMs = age.Milliseconds()
		}
	}
	// This read-only offset lets the UI interpolate from the actual tick time.
	// It never advances the persisted timer or counts time across interruptions.
	return Response{State: cloneState(e.state), SavedAt: e.savedAt, Warning: e.warning, SaveError: e.saveErr, Now: stamp(now), TimerSampleAgeMs: sampleAgeMs, EventSeq: e.eventSeq}
}
func (e *Engine) Snapshot() Response { e.mu.Lock(); defer e.mu.Unlock(); return e.responseLocked() }
func (e *Engine) archiveLocked(status string, now time.Time) {
	t := &e.state.Timer
	if t.Archived || t.ElapsedMs <= 0 || t.Phase != "focus" {
		return
	}
	e.state.History = append(e.state.History, Session{ID: t.ID, Subject: t.Subject, Mode: t.Mode, StartedAt: t.StartedAt, EndedAt: stamp(now), FocusMs: t.ElapsedMs, Status: status})
	t.Archived = true
}
func (e *Engine) creditLocked(from time.Time, ms int64) {
	for ms > 0 {
		nextDay := time.Date(from.Year(), from.Month(), from.Day()+1, 0, 0, 0, 0, from.Location())
		part := nextDay.Sub(from).Milliseconds()
		if part <= 0 || part > ms {
			part = ms
		}
		day := from.Format("2006-01-02")
		e.state.Daily[day] += part
		ms -= part
		from = from.Add(time.Duration(part) * time.Millisecond)
	}
}
func (e *Engine) nextLocked(now time.Time) {
	t := &e.state.Timer
	s := e.state.Settings
	phase := "focus"
	round := t.Round
	if t.Phase == "focus" {
		if t.CompletedFocus%s.Rounds == 0 {
			phase = "long_break"
		} else {
			phase = "short_break"
		}
	} else {
		round = t.CompletedFocus%s.Rounds + 1
	}
	duration := int64(s.FocusMinutes) * 60000
	if phase == "short_break" {
		duration = int64(s.ShortBreakMinutes) * 60000
	}
	if phase == "long_break" {
		duration = int64(s.LongBreakMinutes) * 60000
	}
	*t = Timer{ID: randomID(), Mode: "pomodoro", Phase: phase, DurationMs: duration, Round: round, CompletedFocus: t.CompletedFocus, Subject: t.Subject}
	e.lastTick = now
}
func (e *Engine) advanceLocked(now time.Time) {
	previous := e.lastTick
	if !e.state.Timer.Running {
		e.lastTick = now
		return
	}
	delta := now.Sub(previous)
	if delta < 0 || delta > 10*time.Second {
		e.lastTick = now
		e.state.Timer.Running = false
		e.warning = "Nach einer Unterbrechung wurde der Timer automatisch pausiert. Dein letzter gespeicherter Stand bleibt erhalten."
		e.dirty = true
		return
	}
	ms := delta.Milliseconds()
	if ms <= 0 {
		return
	}
	t := &e.state.Timer
	if t.Mode != "stopwatch" && ms > t.DurationMs-t.ElapsedMs {
		ms = t.DurationMs - t.ElapsedMs
	}
	if ms < 0 {
		ms = 0
	}
	// Keep the fractional millisecond for the next tick rather than rounding
	// down hundreds of times per minute and accumulating clock drift.
	e.lastTick = previous.Add(time.Duration(ms) * time.Millisecond)
	t.ElapsedMs += ms
	if t.Phase == "focus" {
		e.creditLocked(previous, ms)
	}
	e.dirty = true
	if t.Mode != "stopwatch" && t.ElapsedMs >= t.DurationMs {
		t.ElapsedMs = t.DurationMs
		t.Running = false
		t.Completed = true
		e.archiveLocked("completed", now)
		if t.Phase == "focus" {
			t.CompletedFocus++
		}
		e.eventSeq++
		auto := t.Mode == "pomodoro" && ((t.Phase == "focus" && e.state.Settings.AutoStartBreaks) || (t.Phase != "focus" && e.state.Settings.AutoStartFocus))
		if auto {
			e.nextLocked(now)
			e.state.Timer.Running = true
			e.state.Timer.StartedAt = stamp(now)
		}
	}
}
func (e *Engine) Tick(now time.Time) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.tickLocked(now)
}

// Sample the production clock only after taking the engine lock. A timestamp
// from a queued ticker can otherwise precede a concurrent Start/Pause action.
func (e *Engine) TickCurrent() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.tickLocked(e.now())
}
func (e *Engine) tickLocked(now time.Time) error {
	e.advanceLocked(now)
	if e.dirty && (now.Sub(e.lastSave) >= time.Second || !e.state.Timer.Running) {
		return e.saveLocked()
	}
	return nil
}
func (e *Engine) PauseForSystem(reason string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.advanceLocked(e.now())
	e.state.Timer.Running = false
	e.warning = reason
	e.dirty = true
	return e.saveLocked()
}
func (e *Engine) pristineLocked() bool {
	t := e.state.Timer
	return !t.Running && t.ElapsedMs == 0 && !t.Completed && (t.Mode != "pomodoro" || (t.Phase == "focus" && t.CompletedFocus == 0))
}
func (e *Engine) Action(req ActionRequest) (Response, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	now := e.now()
	e.advanceLocked(now)
	fail := func(msg string) (Response, error) { return e.responseLocked(), errors.New(msg) }
	changed := true
	challenge := ""
	importChallenge := ""
	// A confirmation belongs to the exact paused unit the user reviewed.
	// Starting or replacing that unit invalidates any older open dialog.
	switch req.Action {
	case "start", "set_mode", "set_duration", "set_subject", "next", "settings":
		e.resetChallenge = ""
		e.resetTargetMode = ""
	}
	if req.Action != "import_confirm" && req.Action != "import_prepare" && req.Action != "dismiss_warning" && req.Action != "pause" {
		e.importChallenge = ""
		e.importState = nil
	}
	switch req.Action {
	case "start":
		if e.state.Timer.Completed {
			return fail("Diese Einheit ist abgeschlossen. Starte die nächste Phase oder setze den Timer bestätigt zurück.")
		}
		if e.saveErr != "" {
			if err := e.saveLocked(); err != nil {
				return e.responseLocked(), err
			}
		}
		e.state.Timer.Running = true
		e.lastTick = now
		e.warning = ""
		if e.state.Timer.StartedAt == "" {
			e.state.Timer.StartedAt = stamp(now)
		}
	case "pause":
		e.state.Timer.Running = false
	case "dismiss_warning":
		e.warning = ""
		changed = false
	case "set_mode":
		if !e.pristineLocked() {
			return fail("Dein Zeitstand ist geschützt. Bitte zuerst den Timer mit zwei Bestätigungen zurücksetzen.")
		}
		if req.Mode != "countdown" && req.Mode != "stopwatch" && req.Mode != "pomodoro" {
			return fail("Unbekannter Modus.")
		}
		e.state.Timer = freshTimer(req.Mode, e.state.Timer.Subject, e.state.Settings)
	case "set_duration":
		if !e.pristineLocked() {
			return fail("Die Dauer lässt sich nach einem bestätigten Reset ändern.")
		}
		if req.Minutes < 1 || req.Minutes > 1440 || e.state.Timer.Mode != "countdown" {
			return fail("Bitte eine Timerdauer von 1 bis 1440 Minuten wählen.")
		}
		e.state.Settings.CountdownMinutes = req.Minutes
		e.state.Timer.DurationMs = int64(req.Minutes) * 60000
	case "set_subject":
		if !e.pristineLocked() {
			return fail("Dein Thema bleibt dieser Einheit zugeordnet. Du kannst es nach einem bestätigten Reset ändern.")
		}
		subject := strings.TrimSpace(req.Subject)
		if subject == "" || utf8.RuneCountInString(subject) > 80 {
			return fail("Bitte ein Thema mit 1 bis 80 Zeichen eintragen.")
		}
		e.state.Timer.Subject = subject
		found := false
		for _, x := range e.state.Subjects {
			if x == subject {
				found = true
			}
		}
		if !found && len(e.state.Subjects) < 1000 {
			e.state.Subjects = append(e.state.Subjects, subject)
		}
	case "settings":
		if req.Settings == nil {
			return fail("Einstellungen fehlen.")
		}
		if err := validateSettings(*req.Settings); err != nil {
			return e.responseLocked(), err
		}
		pristine := e.pristineLocked()
		if req.Settings.AutoLaunch != e.state.Settings.AutoLaunch {
			if err := configureAutoLaunch(req.Settings.AutoLaunch); err != nil {
				return fail("Autostart konnte nicht eingerichtet werden: " + err.Error())
			}
		}
		e.state.Settings = *req.Settings
		if pristine && e.state.Timer.StartedAt == "" {
			// Theme, language, daily goal and sound settings must never replace
			// a timer (including its stable ID). Only update the current mode's
			// duration when the unit has not started yet.
			switch e.state.Timer.Mode {
			case "countdown":
				e.state.Timer.DurationMs = int64(e.state.Settings.CountdownMinutes) * 60000
			case "pomodoro":
				e.state.Timer.DurationMs = int64(e.state.Settings.FocusMinutes) * 60000
			}
		}
	case "task_add":
		if req.DueAt != "" {
			if _, err := time.Parse(time.RFC3339, req.DueAt); err != nil {
				return fail("Ungültige Deadline.")
			}
		}
		if len(req.Note) > 8000 {
			return fail("Notiz zu lang.")
		}
		if req.Priority != "" && req.Priority != "low" && req.Priority != "normal" && req.Priority != "high" {
			return fail("Ungültige Priorität.")
		}
		title := strings.TrimSpace(req.Title)
		if title == "" || utf8.RuneCountInString(title) > 300 {
			return fail("Eine Aufgabe braucht 1 bis 300 Zeichen.")
		}
		if len(e.state.Tasks) >= 5000 {
			return fail("Die Aufgabenliste ist voll.")
		}
		e.state.Tasks = append(e.state.Tasks, Task{ID: randomID(), Title: title, CreatedAt: stamp(now), DueAt: req.DueAt, Note: strings.TrimSpace(req.Note), Priority: req.Priority})
	case "task_toggle", "task_delete", "task_edit":
		index := -1
		for i, t := range e.state.Tasks {
			if t.ID == req.ID {
				index = i
				break
			}
		}
		if index < 0 {
			return fail("Diese Aufgabe wurde nicht gefunden.")
		}
		if req.Action == "task_toggle" {
			e.state.Tasks[index].Done = !e.state.Tasks[index].Done
			if e.state.Tasks[index].Done {
				e.state.Tasks[index].CompletedAt = stamp(now)
			} else {
				e.state.Tasks[index].CompletedAt = ""
			}
		} else if req.Action == "task_edit" {
			if len(strings.TrimSpace(req.Title)) < 1 || utf8.RuneCountInString(req.Title) > 300 || len(req.Note) > 8000 {
				return fail("Ungültige Aufgabendaten.")
			}
			if req.DueAt != "" {
				if _, err := time.Parse(time.RFC3339, req.DueAt); err != nil {
					return fail("Ungültige Deadline.")
				}
			}
			if req.Priority != "" && req.Priority != "low" && req.Priority != "normal" && req.Priority != "high" {
				return fail("Ungültige Priorität.")
			}
			e.state.Tasks[index].Title = strings.TrimSpace(req.Title)
			e.state.Tasks[index].DueAt = req.DueAt
			e.state.Tasks[index].Note = strings.TrimSpace(req.Note)
			e.state.Tasks[index].Priority = req.Priority
		} else {
			e.state.Tasks = append(e.state.Tasks[:index], e.state.Tasks[index+1:]...)
		}
	case "notes":
		if len(req.Notes) > 500000 {
			return fail("Die Notiz ist zu groß.")
		}
		e.state.Notes = req.Notes
	case "next":
		if e.state.Timer.Mode != "pomodoro" || !e.state.Timer.Completed {
			return fail("Die nächste Phase ist erst nach Abschluss der aktuellen Phase verfügbar.")
		}
		e.nextLocked(now)
	case "reset_prepare":
		if req.Intent != "" && req.Intent != "reset" && req.Intent != "finish" && req.Intent != "switch_mode" {
			return fail("Unbekannte Bestätigung.")
		}
		if req.Intent == "switch_mode" {
			if (req.Mode != "countdown" && req.Mode != "stopwatch" && req.Mode != "pomodoro") || req.Mode == e.state.Timer.Mode {
				return fail("Ungültiger Moduswechsel.")
			}
			e.resetTargetMode = req.Mode
		} else {
			e.resetTargetMode = ""
		}
		e.state.Timer.Running = false
		e.resetChallenge = randomID()
		e.resetIntent = req.Intent
		e.resetExpires = now.Add(2 * time.Minute)
		challenge = e.resetChallenge
	case "reset_confirm":
		if req.Challenge == "" || req.Challenge != e.resetChallenge || now.After(e.resetExpires) {
			return fail("Die zweite Bestätigung fehlt oder ist abgelaufen. Bitte den Vorgang erneut öffnen.")
		}
		e.resetChallenge = ""
		e.importChallenge = ""
		e.importState = nil
		mode := e.state.Timer.Mode
		if e.resetIntent == "switch_mode" {
			mode = e.resetTargetMode
		}
		e.resetTargetMode = ""
		status := "reset"
		if e.resetIntent == "finish" {
			status = "finished"
		}
		e.archiveLocked(status, now)
		e.state.Timer = freshTimer(mode, e.state.Timer.Subject, e.state.Settings)
		e.warning = ""
	case "import_prepare":
		if req.Backup == nil {
			return fail("Die Sicherung fehlt.")
		}
		if err := validateState(*req.Backup); err != nil {
			return e.responseLocked(), err
		}
		e.state.Timer.Running = false
		e.resetChallenge = ""
		e.importState = new(State)
		*e.importState = cloneState(*req.Backup)
		e.importState.Timer.Running = false
		e.importChallenge = randomID()
		e.importExpires = now.Add(2 * time.Minute)
		importChallenge = e.importChallenge
	case "import_confirm":
		if req.Challenge == "" || req.Challenge != e.importChallenge || now.After(e.importExpires) || e.importState == nil {
			return fail("Die zweite Bestätigung fehlt oder ist abgelaufen.")
		}
		// Preserve the replaced state as a separate recovery file before importing.
		prior, _ := json.MarshalIndent(e.state, "", "  ")
		if err := writeAtomic(filepath.Join(e.dir, "before-import-"+now.Format("20060102-150405")+".json"), prior); err != nil {
			return fail("Die Sicherung vor dem Import konnte nicht angelegt werden: " + err.Error())
		}
		revision := e.state.Revision
		deviceID := e.state.DeviceID
		e.state = cloneState(*e.importState)
		e.state.DeviceID = deviceID
		e.state.Revision = revision
		if e.state.Daily == nil {
			e.state.Daily = map[string]int64{}
		}
		e.importState = nil
		e.importChallenge = ""
		e.resetChallenge = ""
		e.lastTick = now
		e.warning = "Sicherung wiederhergestellt. Dein Timer bleibt pausiert."
	default:
		return fail("Unbekannte Aktion.")
	}
	if changed {
		e.dirty = true
		if err := e.saveLocked(); err != nil {
			return e.responseLocked(), err
		}
	}
	r := e.responseLocked()
	r.ResetChallenge = challenge
	r.ImportChallenge = importChallenge
	return r, nil
}

func sortedDailyKeys(daily map[string]int64) []string {
	keys := make([]string, 0, len(daily))
	for k := range daily {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
