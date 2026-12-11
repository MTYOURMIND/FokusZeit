//go:build windows

package main

import "testing"

// 1.4.4 regression: JavaScript emits U+2014 (EM DASH) but the Win32 matcher
// checked only U+2013 (EN DASH), so nativeBrandForegroundWindow never applied
// the high-DPI taskbar icon to the real Chromium window.
func TestNativeAppTitleAcceptsLiveChromiumCaption(t *testing.T) {
	for _, title := range []string{
		"00:00 · Pausiert — FokusZeit",
		"00:03,721 · Paused — FokusZeit",
		"50:00 · FokusZeit — FokusZeit",
		"Geschlossen – Fokuszeit", // old window caption
	} {
		if !nativeAppTitle(title) {
			t.Fatalf("real FokusZeit caption rejected: %q", title)
		}
	}
	for _, title := range []string{"Other browser", "FokusZeit settings", "Unrelated — NotFokusZeit", "FokusZeit"} {
		if nativeAppTitle(title) {
			t.Fatalf("unrelated caption accepted: %q", title)
		}
	}
}
