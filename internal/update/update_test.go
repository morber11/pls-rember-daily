package update

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

const assetName = "PlsRemberDaily.exe"

func serve(t *testing.T, body string) *httptest.Server {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		response.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	return server
}

func payloadDigest() []byte {
	sum := sha256.Sum256([]byte("payload"))
	return sum[:]
}

func TestLatest(t *testing.T) {
	server := serve(t, `{
		"tag_name": "v1.2.3",
		"assets": [
			{"name": "PlsRemberDaily", "browser_download_url": "https://example.com/linux", "digest": "sha256:`+hex.EncodeToString(make([]byte, sha256.Size))+`"},
			{"name": "PlsRemberDaily.exe", "browser_download_url": "https://example.com/windows", "digest": "sha256:`+hex.EncodeToString(payloadDigest())+`"}
		]
	}`)

	release, err := Latest(server.Client(), server.URL, assetName)
	if err != nil {
		t.Fatalf("Latest() error = %v", err)
	}

	if release.Version != "v1.2.3" {
		t.Errorf("Latest() version = %q, want %q", release.Version, "v1.2.3")
	}
	if release.DownloadURL != "https://example.com/windows" {
		t.Errorf("Latest() download URL = %q, want windows asset", release.DownloadURL)
	}
	if !bytes.Equal(release.SHA256, payloadDigest()) {
		t.Errorf("Latest() sha256 = %x, want %x", release.SHA256, payloadDigest())
	}
}

func TestLatestRejectsMissingDigest(t *testing.T) {
	server := serve(t, `{
		"tag_name": "v1.2.3",
		"assets": [{"name": "PlsRemberDaily.exe", "browser_download_url": "https://example.com/windows", "digest": null}]
	}`)

	if _, err := Latest(server.Client(), server.URL, assetName); err == nil {
		t.Fatal("Latest() error = nil, want error for asset without digest")
	}
}

func TestIsNewer(t *testing.T) {
	tests := []struct {
		name    string
		current string
		latest  string
		want    bool
		wantErr bool
	}{
		{name: "numeric comparison", current: "v1.2.0", latest: "v1.10.0", want: true},
		{name: "same version", current: "v1.2.0", latest: "v1.2.0", want: false},
		{name: "older latest", current: "v2.0.0", latest: "v1.9.9", want: false},
		{name: "unversioned build", current: "", latest: "v1.2.0", wantErr: true},
		{name: "missing prefix", current: "v1.2.0", latest: "1.3.0", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := IsNewer(test.current, test.latest)
			if (err != nil) != test.wantErr {
				t.Fatalf("IsNewer(%q, %q) error = %v, wantErr %t", test.current, test.latest, err, test.wantErr)
			}
			if got != test.want {
				t.Errorf("IsNewer(%q, %q) = %t, want %t", test.current, test.latest, got, test.want)
			}
		})
	}
}

func TestDownloadVerifiesDigest(t *testing.T) {
	server := serve(t, "payload")

	t.Run("matching digest", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "update.exe")
		release := Release{DownloadURL: server.URL, SHA256: payloadDigest()}

		if err := Download(server.Client(), release, path); err != nil {
			t.Fatalf("Download() error = %v", err)
		}

		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read downloaded file: %v", err)
		}

		if string(data) != "payload" {
			t.Errorf("downloaded content = %q, want %q", data, "payload")
		}
	})

	t.Run("wrong digest", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "update.exe")
		release := Release{DownloadURL: server.URL, SHA256: make([]byte, sha256.Size)}

		if err := Download(server.Client(), release, path); err == nil {
			t.Fatal("Download() error = nil, want digest mismatch error")
		}

		if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("downloaded file still exists, stat error = %v", err)
		}
	})
}
