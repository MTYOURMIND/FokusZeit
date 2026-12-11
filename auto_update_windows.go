//go:build windows

package main

import (
	"context"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"fokuszeit/internal/releaseupdate"
)

// A release update is checked once, in the background, on a normal app launch.
// Network failure never blocks using the timer, and active focus sessions are
// never interrupted by an update. No background service is installed.
func startAutoUpdate(a *appServer) {
	if a.headless {
		return
	}
	executable, err := os.Executable()
	if err != nil {
		return
	}
	installed := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "FokusZeit", "FokusZeit.exe")
	if !strings.EqualFold(filepath.Clean(executable), filepath.Clean(installed)) {
		return
	}
	go func() {
		select {
		case <-time.After(1500 * time.Millisecond):
		case <-a.stop:
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		client := &http.Client{Timeout: 9 * time.Second}
		available, err := releaseupdate.ReadLatest(ctx, client, appVersion)
		if err != nil || available == nil {
			return
		}
		if a.engine.Snapshot().State.Timer.Running {
			return
		}
		setup, err := releaseupdate.DownloadVerified(ctx, client, available, os.TempDir())
		if err != nil {
			return
		}
		if a.engine.Snapshot().State.Timer.Running {
			_ = os.Remove(setup)
			return
		}
		if _, err = a.engine.Action(ActionRequest{Action: "pause"}); err != nil {
			_ = os.Remove(setup)
			return
		}
		cmd := exec.Command(setup, "--silent", "--wait-pid", strconv.Itoa(os.Getpid()))
		if err = cmd.Start(); err != nil {
			_ = os.Remove(setup)
			return
		}
		_ = cmd.Process.Release()
		// Setup waits for this process to exit before replacing FokusZeit.exe.
		closeDesktopWindows()
		a.stopOnce.Do(func() { close(a.stop) })
	}()
}
