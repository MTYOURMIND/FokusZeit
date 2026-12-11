package main

import (
	"bytes"
	"fmt"
	"image/png"
	"net/http"
	"os"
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

// Regression: the actual Windows taskbar icon belongs to Chromium's app-mode
// window and is chosen from the PAGE favicon. An inline low-resolution icon was
// different from the properly embedded EXE icon in FokusZeit 1.4.3.
func TestBrowserTaskbarFaviconIsVersionedHighResolution(t *testing.T) {
	a, handler := testServer(t)
	page := apiRequest(a, handler, http.MethodGet, "/", "")
	html := page.Body.String()
	if strings.Contains(html, "data:image/svg+xml") {
		t.Fatal("old inline site icon could still override the taskbar icon")
	}
	icon, err := os.ReadFile("assets/app.ico")
	if err != nil {
		t.Fatal(err)
	}
	ico := apiRequest(a, handler, http.MethodGet, "/favicon-v146.ico", "")
	if ico.Code != http.StatusOK || !bytes.Equal(ico.Body.Bytes(), icon) {
		t.Fatalf("browser favicon not identical to EXE icon: status %d", ico.Code)
	}
	for _, size := range []int{16, 20, 24, 32, 40, 48, 256} {
		name := fmt.Sprintf("icon-v146-%d.png", size)
		if !strings.Contains(html, "href=\"/"+name+"\"") {
			t.Fatalf("missing %s link", name)
		}
		res := apiRequest(a, handler, http.MethodGet, "/"+name, "")
		if res.Code != http.StatusOK || !strings.Contains(res.Header().Get("Content-Type"), "image/png") {
			t.Fatalf("%s missing or MIME type invalid: %d %s", name, res.Code, res.Header().Get("Content-Type"))
		}
		config, err := png.DecodeConfig(bytes.NewReader(res.Body.Bytes()))
		if err != nil || config.Width != size || config.Height != size {
			t.Fatalf("%s not a real %dpx icon: %+v %v", name, size, config, err)
		}
	}
	if res := apiRequest(a, handler, http.MethodGet, "/favicon-v145.ico", ""); res.Code != http.StatusNotFound {
		t.Fatal("unlisted icon unexpectedly served")
	}
}

func TestFooterHasNoMotivationalTagline(t *testing.T) {
	a, handler := testServer(t)
	page := apiRequest(a, handler, http.MethodGet, "/", "")
	html := page.Body.String()
	matched := regexp.MustCompile(`(?s)<footer class="app-footer">(.*?)</footer>`).FindStringSubmatch(html)
	if len(matched) != 2 {
		t.Fatal("app footer missing")
	}
	if strings.Contains(matched[1], "Ein Schritt nach dem anderen") || strings.Count(matched[1], "<span") != 2 {
		t.Fatalf("footer should contain only version and local-storage status: %s", matched[1])
	}
}
