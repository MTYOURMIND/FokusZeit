//go:build !windows

package main

// Native mini-window/topmost controls belong to the Windows app. The local
// development server still supports the responsive compact UI, without changing
// any operating-system window or claiming that a pin operation succeeded.
func desktopWindowCapabilities() bool { return false }

func desktopWindowControl(clientID, expectedTitle, mode string, alwaysOnTop bool) (WindowResult, error) {
	return WindowResult{Supported: false, Mode: mode, AlwaysOnTop: false}, nil
}

func closeDesktopWindows() {}
