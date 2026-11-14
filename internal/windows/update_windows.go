//go:build windows

package windows

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"time"

	"plsremberdaily/internal/appdata"
	"plsremberdaily/internal/update"
)

const updateTimeout = 5 * time.Minute

func Update() error {
	appDirectory, err := appdata.Directory()
	if err != nil {
		return err
	}

	installedPath := installedExecutablePath(appDirectory)

	if err := os.Remove(installedPath + ".old"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove previous executable: %w", err)
	}

	client := &http.Client{Timeout: updateTimeout}

	release, err := update.Latest(client, update.LatestReleaseURL, appdata.Name+".exe")
	if err != nil {
		return err
	}

	newer, err := update.IsNewer(update.Version, release.Version)
	if err != nil {
		return err
	}

	if !newer {
		return nil
	}

	if !AskToUpdate(release.Version) {
		return nil
	}

	err = replaceExecutable(client, release, installedPath)
	ShowUpdateResult(release.Version, err)

	return err
}

func replaceExecutable(client *http.Client, release update.Release, installedPath string) error {
	newPath := installedPath + ".new"
	oldPath := installedPath + ".old"

	if err := update.Download(client, release, newPath); err != nil {
		return err
	}

	// windows cannot overwrite a running executable but it can rename it
	if err := os.Rename(installedPath, oldPath); err != nil {
		os.Remove(newPath)
		return fmt.Errorf("move current executable aside: %w", err)
	}

	if err := os.Rename(newPath, installedPath); err != nil {
		os.Rename(oldPath, installedPath)
		return fmt.Errorf("move new executable into place: %w", err)
	}

	return nil
}
