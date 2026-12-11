//go:build windows

package main

import (
	"errors"
	"time"
	"unsafe"
)

// Chromium's --app window owns the Windows taskbar button. The EXE resource
// alone does NOT determine the live icon. Give the verified foreground
// FokusZeit window the EXE's genuine multi-resolution Windows icon, matching
// the browser favicon; never update arbitrary windows or a browser class.
//
// This is intentionally a short-lived worker, not a polling service, to keep
// FokusZeit's background CPU and RAM footprint minimal.
func nativeBrandTaskbarWindow() {
	ticker := time.NewTicker(350 * time.Millisecond)
	defer ticker.Stop()
	timeout := time.NewTimer(30 * time.Second)
	defer timeout.Stop()
	for {
		if nativeBrandForegroundWindow() {
			// Chromium can change the HWND icon at different startup stages.
			// Reapply twice after the first successful validation (not forever).
			for _, pause := range []time.Duration{1200 * time.Millisecond, 2000 * time.Millisecond} {
				time.Sleep(pause)
				_ = nativeBrandForegroundWindow()
			}
			return
		}
		select {
		case <-ticker.C:
		case <-timeout.C:
			return // The PNG/ICO favicon is the safe fallback.
		}
	}
}

func nativeBrandForegroundWindow() bool {
	nativeWindowsMu.Lock()
	defer nativeWindowsMu.Unlock()
	hwnd, _, _ := platformUser.NewProc("GetForegroundWindow").Call()
	if hwnd == 0 {
		return false
	}
	if _, _, _, err := nativeValidateWindow(hwnd); err != nil {
		return false
	}
	return nativeSetAppWindowIcon(hwnd) == nil
}

func nativeSetAppWindowIcon(hwnd uintptr) error {
	instance, _, _ := platformKernel.NewProc("GetModuleHandleW").Call(0)
	if instance == 0 {
		return errors.New("no application module")
	}
	dpi := uintptr(96)
	if proc := platformUser.NewProc("GetDpiForWindow"); proc.Find() == nil {
		if current, _, _ := proc.Call(hwnd); current >= 96 && current <= 960 {
			dpi = current
		}
	}
	metric := func(which, defaultSize uintptr) uintptr {
		if proc := platformUser.NewProc("GetSystemMetricsForDpi"); proc.Find() == nil {
			if v, _, _ := proc.Call(which, dpi); v != 0 {
				return v
			}
		}
		if v, _, _ := platformUser.NewProc("GetSystemMetrics").Call(which); v != 0 {
			return v
		}
		return defaultSize
	}
	// 49 = SM_CXSMICON, 11 = SM_CXICON; include the exact display DPI.
	smallSize, largeSize := metric(49, 16), metric(11, 32)
	load := platformUser.NewProc("LoadImageW")
	const imageIcon = 1
	const lrShared = 0x8000
	// RT_GROUP_ICON resource ID 1, embedded separately at 9 real resolutions.
	small, _, _ := load.Call(instance, 1, imageIcon, smallSize, smallSize, lrShared)
	large, _, _ := load.Call(instance, 1, imageIcon, largeSize, largeSize, lrShared)
	if small == 0 || large == 0 {
		return errors.New("cannot load embedded icon")
	}
	send := platformUser.NewProc("SendMessageTimeoutW")
	// WM_SETICON 0x80, ICON_SMALL 0 / ICON_BIG 1 / ICON_SMALL2 2.
	// An unresponsive Chromium window must never block the timer's process.
	for _, entry := range [...]struct{ kind, handle uintptr }{{0, small}, {1, large}, {2, small}} {
		var previous uintptr
		ok, _, _ := send.Call(hwnd, 0x80, entry.kind, entry.handle, 0x0002, 150, uintptr(unsafe.Pointer(&previous)))
		if ok == 0 {
			return errors.New("icon message timed out")
		}
	}
	return nil
}
