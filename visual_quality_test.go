package main

import (
	"bytes"
	"encoding/binary"
	"image/png"
	"os"
	"strings"
	"testing"
)

// Check the bytes Windows actually embeds, not just the standalone asset.
// Taskbar, setup and shortcuts must have the same real multi-size resource.
func TestIconHasAllWindowsSizesAndIsEmbedded(t *testing.T) {
	icon, err := os.ReadFile("assets/app.ico")
	if err != nil {
		t.Fatal(err)
	}
	if len(icon) < 150 || binary.LittleEndian.Uint16(icon[2:4]) != 1 {
		t.Fatal("invalid ICO header")
	}
	count := int(binary.LittleEndian.Uint16(icon[4:6]))
	expected := []int{16, 20, 24, 32, 40, 48, 64, 128, 256}
	if count != len(expected) {
		t.Fatalf("expected 9 Windows icon resolutions; got %d", count)
	}
	appResource, err := os.ReadFile("resource_windows_amd64.syso")
	if err != nil {
		t.Fatal(err)
	}
	setupResource, err := os.ReadFile("cmd/fokuszeit-setup/resource_windows_amd64.syso")
	if err != nil {
		t.Fatal(err)
	}
	for i, size := range expected {
		entry := icon[6+i*16 : 6+(i+1)*16]
		w, h := int(entry[0]), int(entry[1])
		if w == 0 {
			w = 256
		}
		if h == 0 {
			h = 256
		}
		if w != size || h != size {
			t.Fatalf("entry %d: %dx%d instead of %dx%d", i, w, h, size, size)
		}
		length := int(binary.LittleEndian.Uint32(entry[8:12]))
		offset := int(binary.LittleEndian.Uint32(entry[12:16]))
		if offset+length > len(icon) {
			t.Fatalf("out-of-range icon %d", size)
		}
		data := icon[offset : offset+length]
		config, err := png.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("%dpx PNG: %v", size, err)
		}
		if config.Width != size || config.Height != size {
			t.Fatalf("incorrect PNG size: %d", size)
		}
		if !bytes.Contains(appResource, data) || !bytes.Contains(setupResource, data) {
			t.Fatalf("%dpx icon is not embedded in app and installer", size)
		}
	}
}

func TestHighDPIManifestAndVersionMetadata(t *testing.T) {
	manifest, err := os.ReadFile("assets/app.manifest")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(manifest, []byte("PerMonitorV2")) {
		t.Fatal("Windows PerMonitorV2 DPI awareness missing")
	}
	if !bytes.Contains(manifest, []byte("1.4.6.0")) {
		t.Fatal("old app manifest version")
	}
	for _, name := range []string{"resource_windows_amd64.syso", "cmd/fokuszeit-setup/resource_windows_amd64.syso"} {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(b, []byte("1.4.6.0")) {
			t.Fatalf("%s still contains old manifest", name)
		}
		version := []byte{'1', 0, '.', 0, '4', 0, '.', 0, '6', 0}
		if bytes.Count(b, version) != 2 {
			t.Fatalf("%s VERSIONINFO version is stale", name)
		}
	}
}

func TestFooterNoTinyWindowsFont(t *testing.T) {
	b, err := os.ReadFile("web/app.css")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, "font-size: 14px;") || !strings.Contains(s, "--footer-ink:") || !strings.Contains(s, "-webkit-font-smoothing: auto;") {
		t.Fatal("readable Windows footer and native font rendering rules missing")
	}
}
