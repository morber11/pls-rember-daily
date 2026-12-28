//go:build linux

package linux

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestReplaceExecutableKeepsPermissions(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		response.Write([]byte("new"))
	}))
	t.Cleanup(server.Close)

	directory := t.TempDir()
	executable := filepath.Join(directory, "PlsRemberDaily")

	if err := os.WriteFile(executable, []byte("old"), 0o755); err != nil {
		t.Fatalf("write executable: %v", err)
	}

	if err := replaceExecutable(server.Client(), server.URL, executable); err != nil {
		t.Fatalf("replaceExecutable() error = %v", err)
	}

	data, err := os.ReadFile(executable)
	if err != nil {
		t.Fatalf("read executable: %v", err)
	}

	if string(data) != "new" {
		t.Errorf("executable content = %q, want %q", data, "new")
	}

	info, err := os.Stat(executable)
	if err != nil {
		t.Fatalf("stat executable: %v", err)
	}

	if info.Mode().Perm() != 0o755 {
		t.Errorf("executable mode = %v, want %v", info.Mode().Perm(), os.FileMode(0o755))
	}

	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatalf("read directory: %v", err)
	}

	if len(entries) != 1 {
		t.Errorf("directory has %d entries, want only the executable", len(entries))
	}
}

func TestReplaceExecutableKeepsCurrentOnMissingAsset(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(server.Close)

	directory := t.TempDir()
	executable := filepath.Join(directory, "PlsRemberDaily")

	if err := os.WriteFile(executable, []byte("old"), 0o755); err != nil {
		t.Fatalf("write executable: %v", err)
	}

	if err := replaceExecutable(server.Client(), server.URL, executable); err == nil {
		t.Fatal("replaceExecutable() error = nil, want error for missing asset")
	}

	data, err := os.ReadFile(executable)
	if err != nil {
		t.Fatalf("read executable: %v", err)
	}

	if string(data) != "old" {
		t.Errorf("executable content = %q, want %q", data, "old")
	}

	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatalf("read directory: %v", err)
	}

	if len(entries) != 1 {
		t.Errorf("directory has %d entries, want only the executable", len(entries))
	}
}
