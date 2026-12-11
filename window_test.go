//go:build !windows

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestMiniWindowRequestsDoNotPauseResetOrRewriteTimer(t *testing.T) {
	a, handler := testServer(t)
	actionOK(t, a.engine, ActionRequest{Action: "start"})
	before := a.engine.Snapshot()
	for _, mode := range []string{"mini", "normal", "mini"} {
		w := apiRequest(a, handler, "POST", "/api/window", `{"clientId":"window-test-123","title":"50:00 · Fokuszeit – Fokuszeit","mode":"`+mode+`","alwaysOnTop":true}`)
		if w.Code != 200 {
			t.Fatalf("mode %s: %d %s", mode, w.Code, w.Body.String())
		}
		var result WindowResult
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if result.Mode != mode || result.Supported || result.AlwaysOnTop {
			t.Fatalf("unsupported platform falsely advertised native pin: %#v", result)
		}
		if after := a.engine.Snapshot(); !reflect.DeepEqual(before.State, after.State) || before.SavedAt != after.SavedAt {
			t.Fatal("window view modified persistent timer")
		}
	}
	read := apiRequest(a, handler, "GET", "/api/window?clientId=window-test-123", "")
	var result WindowResult
	_ = json.Unmarshal(read.Body.Bytes(), &result)
	if result.Mode != "mini" || result.Version != appVersion {
		t.Fatalf("reload lost window state: %#v", result)
	}
}

func TestWindowControlsAreAuthenticatedAndValidateInputs(t *testing.T) {
	a, handler := testServer(t)
	request := httptest.NewRequest(http.MethodPost, a.origin+"/api/window", strings.NewReader(`{"clientId":"window-123","mode":"mini"}`))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatal("window controls allowed without token")
	}
	for _, body := range []string{
		`{"clientId":"x","mode":"mini"}`,
		`{"clientId":"window-123","mode":"delete"}`,
		`{"clientId":"window-123","mode":"mini","title":"bad\u0000title"}`,
		`{"clientId":"window-123","mode":"mini","hwnd":123}`,
		`{"clientId":"window-123","mode":"mini"}{}`,
	} {
		w := apiRequest(a, handler, "POST", "/api/window", body)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("invalid window request accepted: %s", body)
		}
	}
}

func TestQuitRequiresAuthenticationAndSuccessfulSave(t *testing.T) {
	a, handler := testServer(t)
	actionOK(t, a.engine, ActionRequest{Action: "start"})
	request := httptest.NewRequest(http.MethodPost, a.origin+"/api/quit", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden || !a.engine.Snapshot().State.Timer.Running {
		t.Fatal("unauthenticated request quit app")
	}
	oldDir := a.engine.dir
	a.engine.dir = filepath.Join(oldDir, "missing", "directory")
	w := apiRequest(a, handler, "POST", "/api/quit", "")
	if w.Code != http.StatusInternalServerError || !strings.Contains(w.Body.String(), "saveError") {
		t.Fatalf("quit claimed successful failed save: %d %s", w.Code, w.Body.String())
	}
	select {
	case <-a.stop:
		t.Fatal("quit despite failed save")
	case <-time.After(250 * time.Millisecond):
	}
	a.engine.dir = oldDir
	w = apiRequest(a, handler, "POST", "/api/quit", "")
	if w.Code != http.StatusOK || a.engine.Snapshot().State.Timer.Running || !strings.Contains(w.Body.String(), `"saved":true`) {
		t.Fatalf("successful quit failed: %d %s", w.Code, w.Body.String())
	}
	select {
	case <-a.stop:
	case <-time.After(time.Second):
		t.Fatal("quit did not stop server after committing state")
	}
	stored, err := readDisk(filepath.Join(oldDir, "state.json"))
	if err != nil || stored.Timer.Running {
		t.Fatalf("quit did not persist pause: %v", err)
	}
}
