//go:build windows

package windows

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"plsremberdaily/internal/filemode"
)

func TestInstallExecutableCopiesIntoAppDirectory(t *testing.T) {
	executable := filepath.Join(t.TempDir(), "downloaded.exe")
	content := []byte("executable content")

	if err := os.WriteFile(executable, content, filemode.OwnerReadWriteExecute); err != nil {
		t.Fatalf("write executable: %v", err)
	}

	appDirectory := filepath.Join(t.TempDir(), "PlsRemberDaily")

	installedPath, err := installExecutable(appDirectory, executable)
	if err != nil {
		t.Fatalf("installExecutable() error = %v", err)
	}

	want := filepath.Join(appDirectory, "PlsRemberDaily.exe")
	if installedPath != want {
		t.Errorf("installExecutable() = %q, want %q", installedPath, want)
	}

	data, err := os.ReadFile(installedPath)
	if err != nil {
		t.Fatalf("read installed executable: %v", err)
	}

	if !bytes.Equal(data, content) {
		t.Errorf("installed executable content = %q, want %q", data, content)
	}
}

func TestRemoveAppDirectoryRemovesInstalledFiles(t *testing.T) {
	appDirectory := filepath.Join(t.TempDir(), "PlsRemberDaily")

	if err := os.MkdirAll(appDirectory, filemode.OwnerReadWriteExecute); err != nil {
		t.Fatalf("create app directory: %v", err)
	}

	for _, name := range []string{"PlsRemberDaily.exe", "state.json"} {
		if err := os.WriteFile(filepath.Join(appDirectory, name), nil, filemode.OwnerReadWrite); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	executable := filepath.Join(t.TempDir(), "downloaded.exe")

	if err := removeAppDirectory(appDirectory, executable); err != nil {
		t.Fatalf("removeAppDirectory() error = %v", err)
	}

	if _, err := os.Stat(appDirectory); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("app directory still exists, stat error = %v", err)
	}
}
