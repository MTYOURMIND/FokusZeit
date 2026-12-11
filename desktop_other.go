//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
)

// These helpers support local development and tests; the distributed desktop
// application targets Windows.
func launchDesktop(appURL, dataDir string) error {
	command := "xdg-open"
	if runtime.GOOS == "darwin" {
		command = "open"
	}
	cmd := exec.Command(command, appURL)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func atomicReplace(src, dst string) error {
	if err := os.Rename(src, dst); err != nil {
		return err
	}
	// Persist the directory entry on filesystems that support directory fsync.
	if dir, err := os.Open(filepath.Dir(dst)); err == nil {
		defer dir.Close()
		return dir.Sync()
	}
	return nil
}

func alertError(message string) { fmt.Fprintln(os.Stderr, "FokusZeit:", message) }

func appLock(dataDir string) (func(), bool, error) {
	f, err := os.OpenFile(filepath.Join(dataDir, ".instance.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return func() {}, false, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		if err == syscall.EWOULDBLOCK || err == syscall.EAGAIN {
			return func() {}, false, nil
		}
		return func() {}, false, err
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
			_ = f.Close()
		})
	}, true, nil
}

func onPowerEvent(callback func()) func() { return func() {} }
