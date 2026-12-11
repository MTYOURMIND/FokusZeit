package main

import (
	"net/http"
	"regexp"
	"strings"
	"testing"
)

// Regression for 1.4.1: locale.js was embedded but omitted from the HTTP
// static-file allowlist. The entire app appeared to hang at "Connecting ...".
// Every resource referenced by the shipped HTML must be served by the SAME
// handler as the production Windows executable, not a mock file server.
func TestEveryShippedFrontendAssetIsServedByRealRouter(t *testing.T) {
	a, handler := testServer(t)
	page := apiRequest(a, handler, http.MethodGet, "/", "")
	if page.Code != http.StatusOK {
		t.Fatalf("index unavailable: %d: %s", page.Code, page.Body.String())
	}
	html := page.Body.String()
	re := regexp.MustCompile(`(?:src|href)="/([^"#?]+\.(?:js|css))"`)
	matches := re.FindAllStringSubmatch(html, -1)
	if len(matches) < 3 {
		t.Fatalf("expected app, locale and CSS assets, found %v", matches)
	}
	got := make(map[string]bool)
	for _, m := range matches {
		name := m[1]
		response := apiRequest(a, handler, http.MethodGet, "/"+name, "")
		if response.Code != http.StatusOK {
			t.Errorf("asset %s returned %d (previously the i18n startup bug)", name, response.Code)
			continue
		}
		if response.Body.Len() < 100 {
			t.Errorf("asset %s unexpectedly empty", name)
		}
		mime := response.Header().Get("Content-Type")
		if strings.HasSuffix(name, ".js") && !strings.Contains(mime, "javascript") {
			t.Errorf("asset %s wrong MIME type %q", name, mime)
		}
		if strings.HasSuffix(name, ".css") && !strings.Contains(mime, "text/css") {
			t.Errorf("asset %s wrong MIME type %q", name, mime)
		}
		got[name] = true
	}
	if !got["locale.js"] || !got["app.js"] || !got["app.css"] {
		t.Fatalf("required assets missing: %v", got)
	}
	res := apiRequest(a, handler, http.MethodGet, "/secrets.txt", "")
	if res.Code != http.StatusNotFound {
		t.Fatalf("unlisted assets must remain private, got %d", res.Code)
	}
}
