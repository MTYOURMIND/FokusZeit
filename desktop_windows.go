//go:build windows

package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

var (
	platformKernel = syscall.NewLazyDLL("kernel32.dll")
	platformUser   = syscall.NewLazyDLL("user32.dll")
	platformShell  = syscall.NewLazyDLL("shell32.dll")
	platformWTS    = syscall.NewLazyDLL("wtsapi32.dll")
)

// launchDesktop opens the embedded local UI in its own browser app window.
// Profiles are dedicated to FokusZeit and never reuse a personal browser profile.
// All arguments go directly to CreateProcess, without cmd.exe or PowerShell.
func launchDesktop(appURL, dataDir string) error {
	type browser struct{ name, relative string }
	browsers := []browser{
		{"edge", filepath.Join("Microsoft", "Edge", "Application", "msedge.exe")},
		{"chrome", filepath.Join("Google", "Chrome", "Application", "chrome.exe")},
		{"brave", filepath.Join("BraveSoftware", "Brave-Browser", "Application", "brave.exe")},
	}
	roots := []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("ProgramW6432"), os.Getenv("LOCALAPPDATA")}
	seen := make(map[string]bool)
	var lastErr error
	for _, b := range browsers {
		for _, root := range roots {
			if root == "" {
				continue
			}
			candidate := filepath.Join(root, b.relative)
			key := strings.ToLower(candidate)
			if seen[key] {
				continue
			}
			seen[key] = true
			if info, err := os.Stat(candidate); err != nil || info.IsDir() {
				continue
			}
			profile := filepath.Join(dataDir, "browser-profile", b.name)
			if err := os.MkdirAll(profile, 0700); err != nil {
				return fmt.Errorf("Browser-Profil konnte nicht angelegt werden: %w", err)
			}
			cmd := exec.Command(candidate,
				"--app="+appURL,
				"--user-data-dir="+profile,
				"--no-first-run",
				"--no-default-browser-check",
				"--disable-background-mode",
				"--window-size=1160,860",
			)
			if err := cmd.Start(); err == nil {
				markDesktopBrowserLaunch(candidate)
				// The browser may hand off to another process. Server lifetime is
				// intentionally controlled by UI connections, not this process handle.
				_ = cmd.Process.Release()
				return nil
			} else {
				lastErr = err
			}
		}
	}
	// A browser in an uncommon installation location can still handle the URL.
	markDesktopFallbackLaunch()
	open, _ := syscall.UTF16PtrFromString("open")
	target, err := syscall.UTF16PtrFromString(appURL)
	if err != nil {
		return err
	}
	r, _, callErr := platformShell.NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(open)), uintptr(unsafe.Pointer(target)), 0, 0, 1)
	if r > 32 {
		return nil
	}
	if lastErr != nil {
		return fmt.Errorf("FokusZeit konnte kein Fenster öffnen: %w. Bitte Microsoft Edge, Chrome oder Brave installieren oder aktualisieren", lastErr)
	}
	return fmt.Errorf("FokusZeit konnte keinen Browser öffnen (Windows-Code %d, %v). Bitte Microsoft Edge, Chrome oder Brave installieren", r, callErr)
}

// atomicReplace publishes an already written, synced, closed temporary file.
// The caller must put it in the same directory as dst. A failed replacement
// preserves the original destination. No delete-before-rename gap is introduced.
func atomicReplace(src, dst string) error {
	from, err := syscall.UTF16PtrFromString(src)
	if err != nil {
		return err
	}
	to, err := syscall.UTF16PtrFromString(dst)
	if err != nil {
		return err
	}
	const moveReplaceExisting = 0x1
	const moveWriteThrough = 0x8
	r, _, callErr := platformKernel.NewProc("MoveFileExW").Call(uintptr(unsafe.Pointer(from)), uintptr(unsafe.Pointer(to)), moveReplaceExisting|moveWriteThrough)
	if r == 0 {
		return fmt.Errorf("Gespeicherten Stand ersetzen: %w", callErr)
	}
	return nil
}

func alertError(message string) {
	text, _ := syscall.UTF16PtrFromString(strings.ReplaceAll(message, "\x00", ""))
	title, _ := syscall.UTF16PtrFromString("FokusZeit")
	const mbOK = 0
	const mbIconError = 0x10
	platformUser.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), mbOK|mbIconError)
}

// appLock uses a kernel-owned named mutex, so a crash never leaves a stale lock.
// The mutex name is specific to this user's data directory and works across
// simultaneous console/RDP sessions that share that directory.
func appLock(dataDir string) (func(), bool, error) {
	canonical, err := filepath.Abs(dataDir)
	if err != nil {
		return func() {}, false, err
	}
	hash := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(canonical))))
	name, _ := syscall.UTF16PtrFromString(fmt.Sprintf("Global\\FokusZeit-%x", hash[:16]))
	handle, _, callErr := platformKernel.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(name)))
	if handle == 0 {
		return func() {}, false, fmt.Errorf("App-Sperre konnte nicht angelegt werden: %w", callErr)
	}
	var once sync.Once
	unlock := func() { once.Do(func() { _ = syscall.CloseHandle(syscall.Handle(handle)) }) }
	if callErr == syscall.ERROR_ALREADY_EXISTS {
		unlock()
		return func() {}, false, nil
	}
	return unlock, true, nil
}

type platformWindowClass struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClassExtra int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	SmallIcon  uintptr
}

type platformMessage struct {
	Window  uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Point   struct{ X, Y int32 }
	Private uint32
}

// onPowerEvent runs callback before suspend, shutdown/logoff and screen lock.
// A hidden top-level window is required: message-only windows do not receive
// system broadcasts. The callback must be short and must not open a dialog.
// The timer's regular checkpoints remain a fallback if Windows terminates the
// process without delivering a notification.
func onPowerEvent(callback func()) func() {
	ready := make(chan uintptr, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		const (
			wmDestroy          = 0x0002
			wmClose            = 0x0010
			wmQueryEndSession  = 0x0011
			wmEndSession       = 0x0016
			wmPowerBroadcast   = 0x0218
			wmWTSSessionChange = 0x02b1
			pbtAPMSuspend      = 0x0004
			pbtAPMResume       = 0x0012
			wtsSessionLogoff   = 0x0006
			wtsSessionLock     = 0x0007
		)
		defWindowProc := platformUser.NewProc("DefWindowProcW")
		destroyWindow := platformUser.NewProc("DestroyWindow")
		postQuit := platformUser.NewProc("PostQuitMessage")
		proc := syscall.NewCallback(func(hwnd uintptr, message uint32, wparam, lparam uintptr) uintptr {
			switch message {
			case wmPowerBroadcast:
				if wparam == pbtAPMSuspend || wparam == pbtAPMResume {
					callback()
				}
				return 1
			case wmQueryEndSession:
				callback()
				return 1 // Never block the user's shutdown or sign-out.
			case wmEndSession:
				if wparam != 0 {
					callback()
				}
				return 0
			case wmWTSSessionChange:
				if wparam == wtsSessionLogoff || wparam == wtsSessionLock {
					callback()
				}
				return 0
			case wmClose:
				destroyWindow.Call(hwnd)
				return 0
			case wmDestroy:
				postQuit.Call(0)
				return 0
			}
			result, _, _ := defWindowProc.Call(hwnd, uintptr(message), wparam, lparam)
			return result
		})
		instance, _, _ := platformKernel.NewProc("GetModuleHandleW").Call(0)
		className, _ := syscall.UTF16PtrFromString(fmt.Sprintf("FokusZeitPowerEvents-%d", os.Getpid()))
		class := platformWindowClass{WndProc: proc, Instance: instance, ClassName: className}
		class.Size = uint32(unsafe.Sizeof(class))
		registered, _, _ := platformUser.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&class)))
		if registered == 0 {
			ready <- 0
			return
		}
		defer platformUser.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(className)), instance)
		hwnd, _, _ := platformUser.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(className)), 0, 0, 0, 0, 0, 0, 0, instance, 0)
		if hwnd == 0 {
			ready <- 0
			return
		}
		// Registration failure is harmless: power/shutdown broadcasts still work.
		if register := platformWTS.NewProc("WTSRegisterSessionNotification"); register.Find() == nil {
			registered, _, _ := register.Call(hwnd, 0)
			if registered != 0 {
				defer platformWTS.NewProc("WTSUnRegisterSessionNotification").Call(hwnd)
			}
		}
		ready <- hwnd
		var msg platformMessage
		getMessage := platformUser.NewProc("GetMessageW")
		translate := platformUser.NewProc("TranslateMessage")
		dispatch := platformUser.NewProc("DispatchMessageW")
		for {
			result, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(result) <= 0 {
				break
			}
			translate.Call(uintptr(unsafe.Pointer(&msg)))
			dispatch.Call(uintptr(unsafe.Pointer(&msg)))
		}
		runtime.KeepAlive(className)
	}()
	hwnd := <-ready
	var once sync.Once
	return func() {
		once.Do(func() {
			if hwnd != 0 {
				platformUser.NewProc("PostMessageW").Call(hwnd, 0x0010, 0, 0)
			}
		})
	}
}
