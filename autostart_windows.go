//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// configureAutoLaunch uses the current user's Run key only; no admin rights,
// machine fingerprint, remote service or elevated task scheduler required.
func configureAutoLaunch(enabled bool) error {
	const key = `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`
	var cmd *exec.Cmd
	if enabled {
		executable, err := os.Executable()
		if err != nil {
			return err
		}
		if strings.ContainsRune(executable, '"') {
			return fmt.Errorf("invalid executable path")
		}
		cmd = exec.Command("reg.exe", "add", key, "/v", "FokusZeit", "/t", "REG_SZ", "/d", `"`+executable+`"`, "/f")
	} else {
		cmd = exec.Command("reg.exe", "delete", key, "/v", "FokusZeit", "/f")
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		// Missing key on an opt-out is not fatal.
		if !enabled {
			return nil
		}
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
