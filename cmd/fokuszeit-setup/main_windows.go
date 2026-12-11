//go:build windows

// FokusZeit's one-file, per-user installer. Works offline and does not require
// administrator access, a service, third-party binaries, or a user account.
package main

import (
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

//go:embed payload/FokusZeit.exe
var payload embed.FS

const version = "1.4.4"

var expectedSHA256 = "" // injected by build script
var legacySHA256 = map[string]bool{
	"00551a5c69598447da083d77f2d63bc264aa075d6317609be145b021995e643e": true, // 1.0
	"ed76467d219962f2e2833c9d63f2f82d1fa4ba2c9f5f29bb5311d14c74b1dcea": true, // 1.1
	// Known original standalone releases; arbitrary binaries are NEVER moved.
	"de77e8b81cebd5ded41238dfa26baa96f1725a3a131204882714bba0ed3f1ac5": true, // 1.3
	"7c054a5560c037adc210a7f521b6a5f3006d7cf81b3f14f06cc2c73c255c8ca3": true, // 1.2
	"6242ec27a9a1eb76320c94ce3d1ec61813175686573e8fa28766850a331d0751": true, // 1.4.0 standalone
	"49dcd5214fd23dcbd01a1a009b235e5b59b2153d9d9275523a05857c45034fe2": true, // 1.4.1 standalone
}

type manifest struct {
	Version     string `json:"version"`
	SHA256      string `json:"sha256"`
	Publisher   string `json:"publisher"`
	InstalledAt string `json:"installedAt"`
}
type runtimeInfo struct {
	URL        string `json:"url"`
	Token      string `json:"token"`
	PID        int    `json:"pid"`
	Executable string `json:"executable"`
}

func message(s string, flags uintptr) uintptr {
	user := syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
	body, _ := syscall.UTF16PtrFromString(s)
	title, _ := syscall.UTF16PtrFromString("FokusZeit Setup | MTYOURMIND")
	r, _, _ := user.Call(0, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), flags)
	return r
}
func die(err error) {
	message("Installation could not be completed.\r\n\r\n"+err.Error()+"\r\n\r\nYour study data has not been deleted.", 0x10)
}
func main() {
	silent := flag.Bool("silent", false, "Automatic update without interactive dialogs")
	waitPID := flag.Int("wait-pid", 0, "Wait until currently running FokusZeit exits")
	noLaunch := flag.Bool("no-launch", false, "Do not launch FokusZeit after installing")
	flag.Parse()
	if err := install(*silent, *waitPID, *noLaunch); err != nil {
		if !*silent {
			die(err)
		}
		os.Exit(1)
	}
}

func waitForPID(pid int, timeout time.Duration) error {
	if pid <= 0 {
		return nil
	}
	kernel := syscall.NewLazyDLL("kernel32.dll")
	h, _, _ := kernel.NewProc("OpenProcess").Call(0x00100000, 0, uintptr(pid))
	if h == 0 {
		return nil
	} // already exited or inaccessible; file operations still checked
	defer kernel.NewProc("CloseHandle").Call(h)
	ms := uint32(timeout / time.Millisecond)
	r, _, _ := kernel.NewProc("WaitForSingleObject").Call(h, uintptr(ms))
	if r == 0x00000102 {
		return errors.New("please close the running FokusZeit window and retry")
	}
	return nil
}
func userDataDirectory() string { return filepath.Join(os.Getenv("APPDATA"), "FokusZeit") }
func runningInstance() (runtimeInfo, bool) {
	var rt runtimeInfo
	b, err := os.ReadFile(filepath.Join(userDataDirectory(), "runtime.json"))
	if err != nil {
		return rt, false
	}
	if json.Unmarshal(b, &rt) != nil || !strings.HasPrefix(rt.URL, "http://127.0.0.1:") || len(rt.Token) != 48 {
		return rt, false
	}
	return rt, true
}
func stopExisting() (runtimeInfo, error) {
	rt, ok := runningInstance()
	if !ok {
		return rt, nil
	}
	req, err := http.NewRequest(http.MethodPost, rt.URL+"/api/quit", nil)
	if err != nil {
		return rt, err
	}
	req.Header.Set("X-Fokus-Token", rt.Token)
	c := http.Client{Timeout: 3 * time.Second}
	res, err := c.Do(req)
	if err != nil {
		return rt, nil
	} // stale runtime record; actual file replacement will check
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return rt, errors.New("running FokusZeit could not safely save and close; close it yourself first")
	}
	return rt, nil
}
func payloadToTemp(dir string) (string, error) {
	src, err := payload.Open("payload/FokusZeit.exe")
	if err != nil {
		return "", err
	}
	defer src.Close()
	tmp, err := os.CreateTemp(dir, ".FokusZeit-new-*.exe")
	if err != nil {
		return "", err
	}
	ok := false
	defer func() {
		_ = tmp.Close()
		if !ok {
			_ = os.Remove(tmp.Name())
		}
	}()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(src, 80<<20))
	if err != nil {
		return "", err
	}
	if n < 1024 || n >= 80<<20 {
		return "", errors.New("invalid application payload")
	}
	if expectedSHA256 == "" || hex.EncodeToString(h.Sum(nil)) != strings.ToLower(expectedSHA256) {
		return "", errors.New("the setup payload failed its integrity check")
	}
	if err = tmp.Sync(); err != nil {
		return "", err
	}
	if err = tmp.Close(); err != nil {
		return "", err
	}
	ok = true
	return tmp.Name(), nil
}
func fileHash(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func backupName(path string) string {
	return path + ".previous-" + time.Now().Format("20060102-150405.000") + ".bak"
}
func replaceExe(incoming, target string) error {
	backup := ""
	if _, err := os.Stat(target); err == nil {
		backup = backupName(target)
		if err := os.Rename(target, backup); err != nil {
			return fmt.Errorf("the old app is still in use: %w", err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.Rename(incoming, target); err != nil {
		if backup != "" {
			_ = os.Rename(backup, target)
		}
		return fmt.Errorf("could not install new executable: %w", err)
	}
	return nil
}
func writeManifest(dir string) error {
	data, err := json.MarshalIndent(manifest{Version: version, SHA256: expectedSHA256, Publisher: "MTYOURMIND", InstalledAt: time.Now().UTC().Format(time.RFC3339)}, "", "  ")
	if err != nil {
		return err
	}
	p := filepath.Join(dir, "install.json")
	temp := p + ".tmp"
	if err := os.WriteFile(temp, data, 0600); err != nil {
		return err
	}
	return os.Rename(temp, p)
}
func powerShellQuoted(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
func createShortcuts(exe string) error {
	// EncodedCommand handles Unicode Windows profile paths without quoting through cmd.exe.
	q := powerShellQuoted(exe)
	script := `$ErrorActionPreference='Stop'; $exe=` + q + `; $w=New-Object -ComObject WScript.Shell; ` +
		`$desktop=[Environment]::GetFolderPath('DesktopDirectory'); ` +
		`$start=Join-Path $env:APPDATA 'Microsoft\Windows\Start Menu\Programs'; ` +
		`foreach($dir in @($desktop,$start)){ if(-not $dir){continue}; ` +
		`$link=$w.CreateShortcut((Join-Path $dir 'FokusZeit.lnk')); ` +
		`$link.TargetPath=$exe; $link.WorkingDirectory=Split-Path $exe; ` +
		`$link.IconLocation="$exe,0"; $link.Description='FokusZeit by MTYOURMIND'; $link.Save() }`
	code := base64.StdEncoding.EncodeToString(utf16le(script))
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-EncodedCommand", code)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("Windows shortcut creation: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}
func utf16le(s string) []byte {
	units := utf16.Encode([]rune(s))
	b := make([]byte, len(units)*2)
	for i, u := range units {
		b[2*i] = byte(u)
		b[2*i+1] = byte(u >> 8)
	}
	return b
}

func archiveLegacy(installedDir string, extra string) {
	// Limited search: never recurse across whole disks. Only exact, known prior
	// FokusZeit release binaries are archived, never arbitrary similarly named EXEs.
	roots := []string{filepath.Join(os.Getenv("USERPROFILE"), "Desktop"), filepath.Join(os.Getenv("USERPROFILE"), "Downloads"), filepath.Join(os.Getenv("OneDrive"), "Desktop"), extra}
	seen := make(map[string]bool)
	for _, root := range roots {
		if root == "" || root == "." {
			continue
		}
		root, _ = filepath.Abs(root)
		if strings.EqualFold(root, installedDir) {
			continue
		}
		visited := 0
		var walk func(string, int)
		walk = func(dir string, depth int) {
			if depth > 5 || visited > 2000 {
				return
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				return
			}
			for _, entry := range entries {
				visited++
				if visited > 2000 {
					return
				}
				path := filepath.Join(dir, entry.Name())
				if entry.IsDir() {
					if depth < 5 && !entry.Type().IsRegular() {
						walk(path, depth+1)
					}
					continue
				}
				if !strings.EqualFold(entry.Name(), "FokusZeit.exe") || strings.EqualFold(path, filepath.Join(installedDir, "FokusZeit.exe")) {
					continue
				}
				key := strings.ToLower(path)
				if seen[key] {
					continue
				}
				seen[key] = true
				digest, err := fileHash(path)
				if err != nil || !legacySHA256[digest] {
					continue
				}
				// Never delete personal data. A .bak file is reversible and not executable.
				_ = os.Rename(path, backupName(path))
			}
		}
		walk(root, 0)
	}
}
func updateAutoLaunch(exe string) {
	// Only migrate if the user already enabled Windows autostart in the app.
	b, err := os.ReadFile(filepath.Join(userDataDirectory(), "state.json"))
	if err != nil {
		return
	}
	var envelope struct {
		State struct {
			Settings struct {
				AutoLaunch bool `json:"autoLaunch"`
			} `json:"settings"`
		} `json:"state"`
	}
	if json.Unmarshal(b, &envelope) != nil || !envelope.State.Settings.AutoLaunch {
		return
	}
	_ = exec.Command("reg.exe", "add", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", "FokusZeit", "/t", "REG_SZ", "/d", `"`+exe+`"`, "/f").Run()
}
func install(silent bool, pid int, noLaunch bool) error {
	root := os.Getenv("LOCALAPPDATA")
	if root == "" {
		return errors.New("LOCALAPPDATA is unavailable")
	}
	dir := filepath.Join(root, "Programs", "FokusZeit")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	target := filepath.Join(dir, "FokusZeit.exe")
	// Never downgrade an installed release. Checksums of payload and target are validated.
	if b, e := os.ReadFile(filepath.Join(dir, "install.json")); e == nil {
		var old manifest
		if json.Unmarshal(b, &old) == nil && versionOlder(version, old.Version) {
			return fmt.Errorf("a newer version %s is already installed", old.Version)
		}
	}
	if pid > 0 {
		if err := waitForPID(pid, 35*time.Second); err != nil {
			return err
		}
	}
	runtime, err := stopExisting()
	if err != nil {
		return err
	}
	if runtime.PID > 0 {
		if err = waitForPID(runtime.PID, 35*time.Second); err != nil {
			return err
		}
	}
	current, err := fileHash(target)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if current != expectedSHA256 {
		temp, err := payloadToTemp(dir)
		if err != nil {
			return err
		}
		defer os.Remove(temp)
		if err = replaceExe(temp, target); err != nil {
			return err
		}
	}
	if err = writeManifest(dir); err != nil {
		return err
	}
	archiveLegacy(dir, filepath.Dir(runtime.Executable))
	if err := createShortcuts(target); err != nil {
		return fmt.Errorf("FokusZeit is installed, but %w", err)
	}
	updateAutoLaunch(target)
	if !noLaunch {
		cmd := exec.Command(target)
		if err := cmd.Start(); err != nil {
			return err
		}
		_ = cmd.Process.Release()
	}
	if !silent { /* no additional dialogs: the installed FokusZeit window opens directly */
	}
	return nil
}
