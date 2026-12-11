package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testServer(t *testing.T) (*appServer, http.Handler) {
	t.Helper()
	e, _ := testEngine(t)
	a := &appServer{engine: e, token: strings.Repeat("a", 48), origin: "http://127.0.0.1:8888", dataDir: e.dir, stop: make(chan struct{}), headless: true}
	return a, a.routes()
}

func apiRequest(a *appServer, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, a.origin+path, strings.NewReader(body))
	r.Header.Set("X-Fokus-Token", a.token)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w
}

func TestAPIAuthorizationRejectsMissingWrongTokensOriginsAndHosts(t *testing.T) {
	a, handler := testServer(t)
	for _, tc := range []struct{ name, token, origin, host string }{
		{"missing-token", "", "", "127.0.0.1:8888"},
		{"wrong-token", "invalid", "", "127.0.0.1:8888"},
		{"foreign-origin", a.token, "https://example.invalid", "127.0.0.1:8888"},
		{"null-origin", a.token, "null", "127.0.0.1:8888"},
		{"foreign-host", a.token, "", "example.invalid:8888"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", a.origin+"/api/state", nil)
			r.Host = tc.host
			r.Header.Set("X-Fokus-Token", tc.token)
			r.Header.Set("Origin", tc.origin)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != http.StatusForbidden {
				t.Fatalf("wanted forbidden, got %d: %s", w.Code, w.Body.String())
			}
		})
	}
	if r := apiRequest(a, handler, "GET", "/api/state", ""); r.Code != http.StatusOK {
		t.Fatalf("valid token denied: %d %s", r.Code, r.Body.String())
	}
	queryRequest := httptest.NewRequest("GET", a.origin+"/api/state?token="+a.token, nil)
	queryResponse := httptest.NewRecorder()
	handler.ServeHTTP(queryResponse, queryRequest)
	if queryResponse.Code != http.StatusOK {
		t.Fatalf("beacon/export query auth denied: %d", queryResponse.Code)
	}
}

func TestAPIRejectsDirectResetTrailingJSONAndUnknownFields(t *testing.T) {
	a, handler := testServer(t)
	for _, body := range []string{`{"action":"reset"}`, `{"action":"finish"}`, `{"action":"reset_confirm"}`, `{"action":"pause"}{"action":"reset_prepare"}`, `{"action":"pause","unknown":true}`} {
		w := apiRequest(a, handler, "POST", "/api/action", body)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("bad request accepted %q: %d %s", body, w.Code, w.Body.String())
		}
	}
	w := apiRequest(a, handler, "GET", "/api/action", "")
	if w.Code != http.StatusMethodNotAllowed || w.Header().Get("Allow") != "POST" {
		t.Fatalf("method not enforced: %d", w.Code)
	}
}

func TestAPIStateAndBackupHaveDefensiveHeadersAndPausedExport(t *testing.T) {
	a, handler := testServer(t)
	actionOK(t, a.engine, ActionRequest{Action: "start"})
	w := apiRequest(a, handler, "GET", "/api/export", "")
	if w.Code != http.StatusOK {
		t.Fatalf("export failed: %d", w.Code)
	}
	var backup State
	if err := json.Unmarshal(w.Body.Bytes(), &backup); err != nil {
		t.Fatal(err)
	}
	if backup.Timer.Running || !a.engine.Snapshot().State.Timer.Running {
		t.Fatal("export must be paused without mutating active timer")
	}
	for key, want := range map[string]string{"Cache-Control": "no-store", "X-Content-Type-Options": "nosniff", "Referrer-Policy": "no-referrer", "X-Frame-Options": "DENY"} {
		if w.Header().Get(key) != want {
			t.Fatalf("missing %s", key)
		}
	}
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Fatal("missing CSP framing restriction")
	}
}

func TestCSVExportNeutralizesFormulaSubjects(t *testing.T) {
	a, handler := testServer(t)
	for _, subject := range []string{"=1+1", " +SUM(A1:A2)", "\t@SUM(A1:A2)", "-2+3"} {
		a.engine.state.History = append(a.engine.state.History, Session{ID: randomID(), Subject: subject, Mode: "countdown", StartedAt: "2026-12-11T12:00:00+03:00", EndedAt: "2026-12-11T12:01:00+03:00", FocusMs: 60000, Status: "completed"})
	}
	w := apiRequest(a, handler, "GET", "/api/history.csv", "")
	if w.Code != http.StatusOK {
		t.Fatalf("CSV failed: %d", w.Code)
	}
	reader := csv.NewReader(strings.NewReader(strings.TrimPrefix(w.Body.String(), "\xef\xbb\xbf")))
	reader.Comma = ';'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 5 {
		t.Fatalf("unexpected CSV rows: %d", len(rows))
	}
	for _, row := range rows[1:] {
		if !strings.HasPrefix(row[2], "'") {
			t.Fatalf("formula subject not neutralized: %#v", row)
		}
	}
}

func TestSSECancellationReleasesWindowConnection(t *testing.T) {
	a, handler := testServer(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := httptest.NewRequest("GET", a.origin+"/api/events?token="+a.token, nil).WithContext(ctx)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "event: ready") {
		t.Fatalf("SSE failed: %d %s", w.Code, w.Body.String())
	}
	if !a.everConnected || a.clients != 0 || a.lastDisconnected.IsZero() {
		t.Fatalf("connection did not release: %#v", a)
	}
}
