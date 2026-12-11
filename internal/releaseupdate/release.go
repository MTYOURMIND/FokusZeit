package releaseupdate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
)

const (
	Repository  = "MTYOURMIND/FokusZeit"
	APIURL      = "https://api.github.com/repos/" + Repository + "/releases/latest"
	SetupName   = "FokusZeit-Setup.exe"
	MaxDownload = 80 << 20
)

var versionPattern = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)$`)

func ParseVersion(s string) ([3]int, error) {
	var v [3]int
	match := versionPattern.FindStringSubmatch(strings.TrimSpace(s))
	if match == nil {
		return v, fmt.Errorf("invalid release version: %q", s)
	}
	for i := 0; i < 3; i++ {
		n, e := strconv.Atoi(match[i+1])
		if e != nil || n < 0 || n > 10000 {
			return v, errors.New("invalid release component")
		}
		v[i] = n
	}
	return v, nil
}
func IsNewer(candidate, current string) bool {
	a, e1 := ParseVersion(candidate)
	b, e2 := ParseVersion(current)
	if e1 != nil || e2 != nil {
		return false
	}
	for i := 0; i < 3; i++ {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

type Asset struct {
	Name        string `json:"name"`
	DownloadURL string `json:"browser_download_url"`
	Digest      string `json:"digest"`
	Size        int64  `json:"size"`
}
type Release struct {
	Tag        string  `json:"tag_name"`
	Draft      bool    `json:"draft"`
	PreRelease bool    `json:"prerelease"`
	Assets     []Asset `json:"assets"`
}
type Available struct {
	Version string
	URL     string
	SHA256  string
	Size    int64
}

func ReadLatest(ctx context.Context, client *http.Client, current string) (*Available, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", APIURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "FokusZeit/"+current)
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return nil, nil
	} // repository or release not published yet
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub returned status %d", res.StatusCode)
	}
	var release Release
	dec := json.NewDecoder(io.LimitReader(res.Body, 1<<20))
	if err := dec.Decode(&release); err != nil {
		return nil, err
	}
	if release.Draft || release.PreRelease || !IsNewer(release.Tag, current) {
		return nil, nil
	}
	for _, asset := range release.Assets {
		if asset.Name != SetupName {
			continue
		}
		prefix := "https://github.com/" + Repository + "/releases/download/"
		if !strings.HasPrefix(asset.DownloadURL, prefix) || !strings.HasSuffix(asset.DownloadURL, "/"+SetupName) {
			return nil, errors.New("invalid update origin")
		}
		digest := strings.TrimPrefix(asset.Digest, "sha256:")
		if len(digest) != 64 {
			return nil, errors.New("missing SHA256 for release asset")
		}
		if _, err := hex.DecodeString(digest); err != nil {
			return nil, err
		}
		if asset.Size < 1 || asset.Size > MaxDownload {
			return nil, errors.New("invalid download size")
		}
		return &Available{Version: strings.TrimPrefix(release.Tag, "v"), URL: asset.DownloadURL, SHA256: strings.ToLower(digest), Size: asset.Size}, nil
	}
	return nil, errors.New("release has no verified Windows setup asset")
}

func DownloadVerified(ctx context.Context, client *http.Client, available *Available, directory string) (string, error) {
	if available == nil || len(available.SHA256) != 64 || available.Size < 1 || available.Size > MaxDownload {
		return "", errors.New("invalid update metadata")
	}
	req, err := http.NewRequestWithContext(ctx, "GET", available.URL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "FokusZeit-Updater")
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return "", fmt.Errorf("download status %d", res.StatusCode)
	}
	tmp, err := os.CreateTemp(directory, "FokusZeit-Setup-*.exe")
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
	hash := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, hash), io.LimitReader(res.Body, MaxDownload+1))
	if err != nil {
		return "", err
	}
	if n != available.Size || n > MaxDownload {
		return "", errors.New("download size mismatch")
	}
	if hex.EncodeToString(hash.Sum(nil)) != available.SHA256 {
		return "", errors.New("update SHA256 mismatch")
	}
	if err := tmp.Sync(); err != nil {
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	ok = true
	return tmp.Name(), nil
}
