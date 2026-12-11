//go:build windows

package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const (
	nativeSWPNosize       = 0x0001
	nativeSWPNomove       = 0x0002
	nativeSWPNozorder     = 0x0004
	nativeSWPNoactivate   = 0x0010
	nativeSWPNoownerorder = 0x0200
	nativeSWPAsync        = 0x4000
	nativeExTopmost       = 0x0008
)

type nativePoint struct{ X, Y int32 }
type nativeRect struct{ Left, Top, Right, Bottom int32 }

// WINDOWPLACEMENT is 44 bytes on Windows, including 64-bit Windows. The
// historical rcDevice field shown in some documentation belongs to _MAC only.
// Placement coordinates remain opaque: restore with SetWindowPlacement, never
// pass its workspace coordinates to a screen-coordinate SetWindowPos call.
type nativePlacement struct {
	Length  uint32
	Flags   uint32
	ShowCmd uint32
	Minimum nativePoint
	Maximum nativePoint
	Normal  nativeRect
}

type nativeMonitorInfo struct {
	Size    uint32
	Monitor nativeRect
	Work    nativeRect
	Flags   uint32
}

type nativeWindowBinding struct {
	Handle         uintptr
	PID            uint32
	Executable     string
	Mode           string
	SavedNormal    nativePlacement
	HasSavedNormal bool
}

var (
	nativeDesktopSupported atomic.Bool
	nativeWindowsMu        sync.Mutex
	nativeBrowserImages    = make(map[string]bool)
	nativeClients          = make(map[string]uintptr)
	nativeWindows          = make(map[uintptr]*nativeWindowBinding)
)

// Called only after launchDesktop successfully launches a dedicated app-mode
// browser with FokusZeit's private profile. Default-browser fallback never
// enables native controls.
func markDesktopBrowserLaunch(executable string) {
	nativeWindowsMu.Lock()
	nativeBrowserImages[strings.ToLower(filepath.Clean(executable))] = true
	nativeWindowsMu.Unlock()
	nativeDesktopSupported.Store(true)
	// The taskbar belongs to the Chromium app-mode window, not the Go EXE.
	// Set the actual window icon after Chromium creates the window.
	go nativeBrandTaskbarWindow()
}

func markDesktopFallbackLaunch() { nativeDesktopSupported.Store(false) }

func desktopWindowCapabilities() bool { return nativeDesktopSupported.Load() }

// desktopWindowControl changes only a foreground app window verified against
// the calling page's frozen document.title, Chromium window class and the exact
// browser executable launched for this application. The caller must keep its
// document.title unchanged until this request finishes. Handles are cached per
// client for restoration and safe shutdown, but a cached handle never bypasses
// the foreground/title/process checks on a later control request.
func desktopWindowControl(clientID, expectedTitle, mode string, alwaysOnTop bool) (WindowResult, error) {
	result := WindowResult{Supported: desktopWindowCapabilities(), Mode: "normal"}
	if !result.Supported {
		return WindowResult{Supported: false, Mode: mode, AlwaysOnTop: false}, nil
	}
	if clientID == "" || len(clientID) > 160 || strings.ContainsAny(clientID, "\x00\r\n") {
		return result, errors.New("Das App-Fenster konnte nicht eindeutig zugeordnet werden. Bitte die App erneut öffnen.")
	}
	if mode != "normal" && mode != "mini" {
		return result, errors.New("Unbekannte Fensteransicht.")
	}
	if len(expectedTitle) > 512 || strings.ContainsAny(expectedTitle, "\x00\r\n") || !nativeAppTitle(expectedTitle) {
		return result, errors.New("Der Fenstertitel konnte nicht bestätigt werden. Bitte direkt im Fokuszeit-Fenster erneut klicken.")
	}

	nativeWindowsMu.Lock()
	defer nativeWindowsMu.Unlock()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	restoreDPI := nativeDPIContext()
	defer restoreDPI()

	foreground, _, _ := platformUser.NewProc("GetForegroundWindow").Call()
	if foreground == 0 {
		return result, errors.New("Bitte zuerst das Fokuszeit-Fenster aktivieren und erneut klicken.")
	}
	pid, image, title, err := nativeValidateWindow(foreground)
	if err != nil {
		return result, errors.New("Bitte direkt im aktiven Fokuszeit-App-Fenster erneut klicken. Andere Fenster werden nicht verändert.")
	}
	// Chromium updates its native caption shortly after document.title. Allow
	// that update to arrive without relaxing any identity or exact-title check.
	for attempt := 0; !nativeExactTitle(title, expectedTitle) && attempt < 10; attempt++ {
		time.Sleep(20 * time.Millisecond)
		currentForeground, _, _ := platformUser.NewProc("GetForegroundWindow").Call()
		if currentForeground != foreground {
			return result, errors.New("Das aktive Fenster hat gewechselt. Bitte im Fokuszeit-Fenster erneut klicken.")
		}
		nextPID, nextImage, nextTitle, verifyErr := nativeValidateWindow(foreground)
		if verifyErr != nil || nextPID != pid || nextImage != image {
			return result, errors.New("Das App-Fenster konnte nicht mehr bestätigt werden. Bitte erneut klicken.")
		}
		title = nextTitle
	}
	if !nativeExactTitle(title, expectedTitle) {
		return result, errors.New("Bitte direkt im aktiven Fokuszeit-App-Fenster erneut klicken. Andere Fenster werden nicht verändert.")
	}
	// Opening another application while an HTTP request is in flight must never
	// cause that other application to be moved or pinned.
	checkForeground, _, _ := platformUser.NewProc("GetForegroundWindow").Call()
	if checkForeground != foreground {
		return result, errors.New("Das aktive Fenster hat gewechselt. Bitte im Fokuszeit-Fenster erneut klicken.")
	}

	window := nativeWindows[foreground]
	if window == nil || window.PID != pid || window.Executable != image {
		window = &nativeWindowBinding{Handle: foreground, PID: pid, Executable: image, Mode: "normal"}
		nativeWindows[foreground] = window
	}
	nativeClients[clientID] = foreground
	nativePruneWindows()
	result.Mode, result.AlwaysOnTop = window.Mode, nativeIsTopmost(foreground)

	before, err := nativeGetPlacement(foreground)
	if err != nil {
		return result, err
	}
	previous := *window
	previousTop := result.AlwaysOnTop
	rollback := func() {
		_ = nativePutPlacement(foreground, before)
		_ = nativeSetTopmost(foreground, previousTop)
		*window = previous
	}

	if mode == "mini" && window.Mode != "mini" {
		window.SavedNormal = before
		window.HasSavedNormal = true
		if err := nativeMakeMini(foreground); err != nil {
			rollback()
			return result, err
		}
		window.Mode = "mini"
	} else if mode == "normal" && window.Mode == "mini" {
		if !window.HasSavedNormal {
			return result, errors.New("Die vorherige Fenstergröße ist nicht verfügbar. Bitte das Fenster am Rand größer ziehen.")
		}
		if err := nativePutPlacement(foreground, window.SavedNormal); err != nil {
			return result, err
		}
		window.Mode = "normal"
		window.HasSavedNormal = false
	}
	if err := nativeSetTopmost(foreground, alwaysOnTop); err != nil {
		rollback()
		return result, err
	}
	// Re-apply on a verified user window interaction: Chrome may replace its
	// window icon after startup when the favicon arrives. Do not fail the
	// timer/mini-window operation solely if Windows rejects the icon message.
	_ = nativeSetAppWindowIcon(foreground)
	return WindowResult{Supported: true, Mode: window.Mode, AlwaysOnTop: nativeIsTopmost(foreground)}, nil
}

// closeDesktopWindows posts a regular close request only to windows previously
// validated by a user interaction. It never enumerates or closes unrelated
// browser windows. The caller saves/pauses the timer before calling this.
func closeDesktopWindows() {
	nativeWindowsMu.Lock()
	defer nativeWindowsMu.Unlock()
	for hwnd, known := range nativeWindows {
		pid, image, title, err := nativeValidateWindow(hwnd)
		if err == nil && pid == known.PID && image == known.Executable && nativeAppTitle(nativeUndecorateTitle(title)) {
			platformUser.NewProc("PostMessageW").Call(hwnd, 0x0010, 0, 0) // WM_CLOSE
		}
	}
}

func nativeAppTitle(title string) bool {
	// The web UI uses the EM dash (U+2014) in the live caption, while
	// older versions used EN dash (U+2013). A mismatched dash prevented
	// nativeValidateWindow from recognizing its own Chromium app window,
	// silently disabling WM_SETICON and making the taskbar icon blurry.
	value := strings.ToLower(strings.TrimSpace(title))
	return strings.HasSuffix(value, " — fokuszeit") || strings.HasSuffix(value, " – fokuszeit")
}

func nativeUndecorateTitle(title string) string {
	for _, suffix := range []string{" - Microsoft Edge", " – Microsoft Edge", " - Google Chrome", " – Google Chrome", " - Brave", " – Brave"} {
		if strings.HasSuffix(title, suffix) {
			return strings.TrimSuffix(title, suffix)
		}
	}
	return title
}

func nativeExactTitle(actual, expected string) bool {
	return actual == expected || nativeUndecorateTitle(actual) == expected
}

// nativeValidateWindow is read-only and must be called under nativeWindowsMu.
func nativeValidateWindow(hwnd uintptr) (uint32, string, string, error) {
	if ok, _, _ := platformUser.NewProc("IsWindow").Call(hwnd); ok == 0 {
		return 0, "", "", errors.New("Fenster wurde geschlossen")
	}
	if root, _, _ := platformUser.NewProc("GetAncestor").Call(hwnd, 2); root != hwnd { // GA_ROOT
		return 0, "", "", errors.New("Kein App-Hauptfenster")
	}
	class := make([]uint16, 128)
	length, _, _ := platformUser.NewProc("GetClassNameW").Call(hwnd, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class)))
	if length == 0 || syscall.UTF16ToString(class[:length]) != "Chrome_WidgetWin_1" {
		return 0, "", "", errors.New("Kein unterstütztes App-Fenster")
	}
	var pid uint32
	if thread, _, _ := platformUser.NewProc("GetWindowThreadProcessId").Call(hwnd, uintptr(unsafe.Pointer(&pid))); thread == 0 || pid == 0 {
		return 0, "", "", errors.New("Fensterprozess ist nicht verfügbar")
	}
	handle, _, err := platformKernel.NewProc("OpenProcess").Call(0x1000, 0, uintptr(pid)) // QUERY_LIMITED_INFORMATION
	if handle == 0 {
		return 0, "", "", fmt.Errorf("Fensterprozess prüfen: %w", err)
	}
	defer syscall.CloseHandle(syscall.Handle(handle))
	path := make([]uint16, 32768)
	size := uint32(len(path))
	if ok, _, err := platformKernel.NewProc("QueryFullProcessImageNameW").Call(handle, 0, uintptr(unsafe.Pointer(&path[0])), uintptr(unsafe.Pointer(&size))); ok == 0 {
		return 0, "", "", fmt.Errorf("Browser prüfen: %w", err)
	}
	image := strings.ToLower(filepath.Clean(syscall.UTF16ToString(path[:size])))
	if !nativeBrowserImages[image] {
		return 0, "", "", errors.New("Dieses Browserfenster wurde nicht von Fokuszeit geöffnet")
	}
	caption := make([]uint16, 1024)
	n, _, _ := platformUser.NewProc("GetWindowTextW").Call(hwnd, uintptr(unsafe.Pointer(&caption[0])), uintptr(len(caption)))
	if n == 0 {
		return 0, "", "", errors.New("Fenstertitel ist nicht verfügbar")
	}
	title := syscall.UTF16ToString(caption[:n])
	if !nativeAppTitle(nativeUndecorateTitle(title)) {
		return 0, "", "", errors.New("Kein Fokuszeit-Fenstertitel")
	}
	return pid, image, title, nil
}

func nativePruneWindows() {
	for hwnd := range nativeWindows {
		if valid, _, _ := platformUser.NewProc("IsWindow").Call(hwnd); valid == 0 {
			delete(nativeWindows, hwnd)
			for client, bound := range nativeClients {
				if bound == hwnd {
					delete(nativeClients, client)
				}
			}
		}
	}
}

func nativeDPIContext() func() {
	set := platformUser.NewProc("SetThreadDpiAwarenessContext")
	if set.Find() != nil {
		return func() {}
	}
	previous, _, _ := set.Call(^uintptr(3)) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 (-4)
	return func() {
		if previous != 0 {
			set.Call(previous)
		}
	}
}

func nativeGetPlacement(hwnd uintptr) (nativePlacement, error) {
	p := nativePlacement{}
	p.Length = uint32(unsafe.Sizeof(p))
	if ok, _, err := platformUser.NewProc("GetWindowPlacement").Call(hwnd, uintptr(unsafe.Pointer(&p))); ok == 0 {
		return p, fmt.Errorf("Vorherige Fensterposition speichern: %w", err)
	}
	return p, nil
}

func nativePutPlacement(hwnd uintptr, p nativePlacement) error {
	p.Length = uint32(unsafe.Sizeof(p))
	p.Flags |= 0x0004 // WPF_ASYNCWINDOWPLACEMENT: never wait on another app's UI thread.
	if ok, _, err := platformUser.NewProc("SetWindowPlacement").Call(hwnd, uintptr(unsafe.Pointer(&p))); ok == 0 {
		return fmt.Errorf("Vorherige Fensterposition wiederherstellen: %w", err)
	}
	return nil
}

func nativeGetRect(hwnd uintptr) (nativeRect, error) {
	r := nativeRect{}
	if ok, _, err := platformUser.NewProc("GetWindowRect").Call(hwnd, uintptr(unsafe.Pointer(&r))); ok == 0 {
		return r, fmt.Errorf("Fenstergröße lesen: %w", err)
	}
	return r, nil
}

func nativeIsTopmost(hwnd uintptr) bool {
	style, _, _ := platformUser.NewProc("GetWindowLongPtrW").Call(hwnd, ^uintptr(19)) // GWL_EXSTYLE (-20)
	return style&nativeExTopmost != 0
}

func nativeSetTopmost(hwnd uintptr, top bool) error {
	insertAfter := ^uintptr(1) // HWND_NOTOPMOST (-2)
	if top {
		insertAfter = ^uintptr(0) // HWND_TOPMOST (-1)
	}
	flags := uintptr(nativeSWPNosize | nativeSWPNomove | nativeSWPNoactivate | nativeSWPNoownerorder | nativeSWPAsync)
	if ok, _, err := platformUser.NewProc("SetWindowPos").Call(hwnd, insertAfter, 0, 0, 0, 0, flags); ok == 0 {
		return fmt.Errorf("Fenster anheften: %w", err)
	}
	// Verify the eventual result of the asynchronous cross-process operation.
	for i := 0; i < 30; i++ {
		if nativeIsTopmost(hwnd) == top {
			return nil
		}
		time.Sleep(20 * time.Millisecond)
	}
	return errors.New("Windows hat das Anheften noch nicht bestätigt. Bitte erneut versuchen.")
}

func nativeMakeMini(hwnd uintptr) error {
	initial, err := nativeGetRect(hwnd)
	if err != nil {
		return err
	}
	monitor, _, _ := platformUser.NewProc("MonitorFromWindow").Call(hwnd, 2) // MONITOR_DEFAULTTONEAREST
	info := nativeMonitorInfo{}
	info.Size = uint32(unsafe.Sizeof(info))
	if ok, _, err := platformUser.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&info))); ok == 0 {
		return fmt.Errorf("Verfügbaren Bildschirmbereich lesen: %w", err)
	}
	dpi := uint32(96)
	if getDPI := platformUser.NewProc("GetDpiForWindow"); getDPI.Find() == nil {
		if value, _, _ := getDPI.Call(hwnd); value >= 48 && value <= 960 {
			dpi = uint32(value)
		}
	}
	// Restoring first makes a maximized window resizable. The caller already
	// captured its complete normal/maximized placement for the return action.
	placement, err := nativeGetPlacement(hwnd)
	if err != nil {
		return err
	}
	if placement.ShowCmd != 1 {
		if ok, _, err := platformUser.NewProc("ShowWindowAsync").Call(hwnd, 9); ok == 0 { // SW_RESTORE
			return fmt.Errorf("Fenster für die Miniansicht vorbereiten: %w", err)
		}
		for i := 0; i < 30; i++ {
			p, _ := nativeGetPlacement(hwnd)
			if p.ShowCmd == 1 {
				break
			}
			if i == 29 {
				return errors.New("Das Fenster konnte noch nicht aus der Vollbildgröße zurückkehren. Bitte erneut versuchen.")
			}
			time.Sleep(20 * time.Millisecond)
		}
	}

	scale := func(value int32) int32 { return int32((int64(value)*int64(dpi) + 48) / 96) }
	client := nativeRect{Right: scale(380), Bottom: scale(290)}
	style, _, _ := platformUser.NewProc("GetWindowLongPtrW").Call(hwnd, ^uintptr(15)) // GWL_STYLE (-16)
	exStyle, _, _ := platformUser.NewProc("GetWindowLongPtrW").Call(hwnd, ^uintptr(19))
	menu, _, _ := platformUser.NewProc("GetMenu").Call(hwnd)
	hasMenu := uintptr(0)
	if menu != 0 {
		hasMenu = 1
	}
	adjusted := false
	if adjust := platformUser.NewProc("AdjustWindowRectExForDpi"); adjust.Find() == nil {
		ok, _, _ := adjust.Call(uintptr(unsafe.Pointer(&client)), uintptr(uint32(style)), hasMenu, uintptr(uint32(exStyle)), uintptr(dpi))
		adjusted = ok != 0
	}
	if !adjusted {
		if ok, _, err := platformUser.NewProc("AdjustWindowRectEx").Call(uintptr(unsafe.Pointer(&client)), uintptr(uint32(style)), hasMenu, uintptr(uint32(exStyle))); ok == 0 {
			return fmt.Errorf("Mini-Fenstergröße berechnen: %w", err)
		}
	}
	width, height := client.Right-client.Left, client.Bottom-client.Top
	work := info.Work
	if work.Right-work.Left <= 0 || work.Bottom-work.Top <= 0 {
		return errors.New("Der verfügbare Bildschirmbereich konnte nicht bestimmt werden.")
	}
	if width > work.Right-work.Left {
		width = work.Right - work.Left
	}
	if height > work.Bottom-work.Top {
		height = work.Bottom - work.Top
	}
	x := initial.Right - width
	y := initial.Top
	x, y = nativeClampPosition(x, y, width, height, work)
	beforeMini, err := nativeGetRect(hwnd)
	if err != nil {
		return err
	}
	if err := nativeMoveSized(hwnd, x, y, width, height); err != nil {
		return err
	}
	// Chromium may enforce a slightly larger minimum width for its titlebar.
	// Respect it, then keep the resulting window inside the monitor work area.
	for i := 0; i < 30; i++ {
		r, err := nativeGetRect(hwnd)
		if err != nil {
			return err
		}
		if r != beforeMini || (r.Right-r.Left == width && r.Bottom-r.Top == height) {
			actualW, actualH := r.Right-r.Left, r.Bottom-r.Top
			fixedX, fixedY := nativeClampPosition(r.Left, r.Top, actualW, actualH, work)
			if fixedX != r.Left || fixedY != r.Top {
				flags := uintptr(nativeSWPNosize | nativeSWPNozorder | nativeSWPNoactivate | nativeSWPNoownerorder | nativeSWPAsync)
				platformUser.NewProc("SetWindowPos").Call(hwnd, 0, uintptr(int64(fixedX)), uintptr(int64(fixedY)), 0, 0, flags)
			}
			return nil
		}
		time.Sleep(20 * time.Millisecond)
	}
	return errors.New("Windows hat die Mini-Fenstergröße noch nicht bestätigt. Bitte erneut versuchen.")
}

func nativeMoveSized(hwnd uintptr, x, y, width, height int32) error {
	flags := uintptr(nativeSWPNozorder | nativeSWPNoactivate | nativeSWPNoownerorder | nativeSWPAsync)
	if ok, _, err := platformUser.NewProc("SetWindowPos").Call(hwnd, 0, uintptr(int64(x)), uintptr(int64(y)), uintptr(width), uintptr(height), flags); ok == 0 {
		return fmt.Errorf("Mini-Fenster anzeigen: %w", err)
	}
	return nil
}

func nativeClampPosition(x, y, width, height int32, work nativeRect) (int32, int32) {
	if x+width > work.Right {
		x = work.Right - width
	}
	if y+height > work.Bottom {
		y = work.Bottom - height
	}
	if x < work.Left {
		x = work.Left
	}
	if y < work.Top {
		y = work.Top
	}
	return x, y
}
