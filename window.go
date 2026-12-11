package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// Window preferences belong to a single browser window, not to the timer.
// Switching views never changes the timer state or its persistent checkpoint.
type WindowResult struct {
	Supported   bool   `json:"supported"`
	Mode        string `json:"mode"`
	AlwaysOnTop bool   `json:"alwaysOnTop"`
	Version     string `json:"version,omitempty"`
}
type windowRequest struct {
	ClientID    string `json:"clientId"`
	Title       string `json:"title"`
	Mode        string `json:"mode"`
	AlwaysOnTop bool   `json:"alwaysOnTop"`
}

func validWindowID(id string) bool {
	if len(id) < 8 || len(id) > 128 {
		return false
	}
	for _, r := range id {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_') {
			return false
		}
	}
	return true
}
func (a *appServer) windowAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Methode nicht erlaubt.", http.StatusMethodNotAllowed)
		return
	}
	if !a.authenticate(w, r) {
		return
	}
	if r.Method == http.MethodGet {
		id := r.URL.Query().Get("clientId")
		if !validWindowID(id) {
			writeJSON(w, 400, map[string]string{"error": "Die Fensterkennung fehlt oder ist ungültig."})
			return
		}
		a.windowsMu.Lock()
		value, ok := a.windows[id]
		a.windowsMu.Unlock()
		if !ok {
			value = WindowResult{Mode: "normal"}
		}
		value.Supported = desktopWindowCapabilities()
		value.Version = appVersion
		writeJSON(w, 200, value)
		return
	}
	defer r.Body.Close()
	var request windowRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, 400, map[string]string{"error": "Die Fensteranfrage ist ungültig."})
		return
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF || !validWindowID(request.ClientID) || (request.Mode != "normal" && request.Mode != "mini") || len(request.Title) > 500 || strings.ContainsAny(request.Title, "\x00\r\n") {
		writeJSON(w, 400, map[string]string{"error": "Die Fensteranfrage ist ungültig."})
		return
	}
	result, err := desktopWindowControl(request.ClientID, request.Title, request.Mode, request.AlwaysOnTop)
	if err != nil {
		writeJSON(w, 409, map[string]string{"error": err.Error()})
		return
	}
	result.Version = appVersion
	a.windowsMu.Lock()
	if a.windows == nil {
		a.windows = map[string]WindowResult{}
	}
	// Entries are tiny and process-local. Old entries can safely be forgotten;
	// the real native window remains validated separately before each action.
	if len(a.windows) > 128 {
		a.windows = map[string]WindowResult{}
	}
	a.windows[request.ClientID] = result
	a.windowsMu.Unlock()
	writeJSON(w, 200, result)
}
