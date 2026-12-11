package releaseupdate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestVersion(t *testing.T) {
	for _, c := range []struct {
		a, b string
		new  bool
	}{{"v1.4.0", "1.3.0", true}, {"v1.4.0", "1.4.0", false}, {"v1.3.1", "1.4.0", false}, {"bad", "1.0.0", false}, {"1.4.0-rc1", "1.3.0", false}} {
		if IsNewer(c.a, c.b) != c.new {
			t.Fatalf("compare %s %s", c.a, c.b)
		}
	}
}
func TestVerifiedDownload(t *testing.T) {
	content := []byte("fake setup file for test")
	hash := sha256.Sum256(content)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(content) }))
	defer srv.Close()
	a := Available{URL: srv.URL, SHA256: hex.EncodeToString(hash[:]), Size: int64(len(content))}
	f, err := DownloadVerified(context.Background(), srv.Client(), &a, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(f)
	if err != nil || string(b) != string(content) {
		t.Fatal("file mismatch")
	}
	a.SHA256 = "0000000000000000000000000000000000000000000000000000000000000000"
	if _, err = DownloadVerified(context.Background(), srv.Client(), &a, t.TempDir()); err == nil {
		t.Fatal("accepted wrong hash")
	}
	_ = io.Discard
}
