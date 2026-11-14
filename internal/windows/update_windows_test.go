//go:build windows

package windows

import (
	"crypto/sha256"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"plsremberdaily/internal/filemode"
	"plsremberdaily/internal/update"
)

func TestReplaceExecutableSwapsInDownloadedVersion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		response.Write([]byte("new"))
	}))
	defer server.Close()

	installedPath := filepath.Join(t.TempDir(), "PlsRemberDaily.exe")
	if err := os.WriteFile(installedPath, []byte("old"), filemode.OwnerReadWriteExecute); err != nil {
		t.Fatalf("write installed executable: %v", err)
	}

	sum := sha256.Sum256([]byte("new"))
	release := update.Release{Version: "v1.2.3", DownloadURL: server.URL, SHA256: sum[:]}

	if err := replaceExecutable(server.Client(), release, installedPath); err != nil {
		t.Fatalf("replaceExecutable() error = %v", err)
	}

	for path, want := range map[string]string{installedPath: "new", installedPath + ".old": "old"} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}

		if string(data) != want {
			t.Errorf("%s content = %q, want %q", path, data, want)
		}
	}

	if _, err := os.Stat(installedPath + ".new"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("downloaded file was left behind, stat error = %v", err)
	}
}
