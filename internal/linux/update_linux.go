//go:build linux

package linux

/*
#include <stdlib.h>
#include "gtk_linux.h"
*/
import "C"

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
	"unsafe"

	"plsremberdaily/internal/appdata"
	"plsremberdaily/internal/update"
)

const updateTimeout = 5 * time.Minute

func Update() error {
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("could not find executable path: %w", err)
	}

	client := &http.Client{Timeout: updateTimeout}

	latest, err := update.LatestRelease(client, update.ReleasesURL, update.Version)
	if err != nil {
		return err
	}

	newer, err := update.IsNewer(update.Version, latest.TagName)
	if err != nil {
		return err
	}

	if !newer {
		return nil
	}

	if !showDialog(update.AvailableMessage(latest)+"\n\nUpdate now?", "Yes", "No") {
		return nil
	}

	downloadURL := update.ReleaseDownloadURL + latest.TagName + "/" + appdata.Name

	// the result window is how a failed update is reported, so that error is not also returned
	message := appdata.Name + " was updated to " + latest.TagName + "\n\nThe new version will start next time"
	if err := replaceExecutable(client, downloadURL, executable); err != nil {
		message = appdata.Name + " could not be updated\n\n" + err.Error()
	}

	showDialog(message, "OK", "")

	return nil
}

func replaceExecutable(client *http.Client, url string, executable string) error {
	info, err := os.Stat(executable)
	if err != nil {
		return fmt.Errorf("read current executable: %w", err)
	}

	response, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("download update: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("download update: %s", response.Status)
	}

	// created next to the executable because rename only replaces within one filesystem
	file, err := os.CreateTemp(filepath.Dir(executable), "."+appdata.Name+"-update-*")
	if err != nil {
		return fmt.Errorf("create update file: %w", err)
	}

	// after a successful rename the temporary name no longer exists, so this removal fails harmlessly
	defer os.Remove(file.Name())

	_, copyErr := io.Copy(file, response.Body)
	closeErr := file.Close()

	if err := errors.Join(copyErr, closeErr); err != nil {
		return fmt.Errorf("write update: %w", err)
	}

	if err := os.Chmod(file.Name(), info.Mode().Perm()); err != nil {
		return fmt.Errorf("set update permissions: %w", err)
	}

	// the running process keeps its open copy, the new file is used from the next start
	if err := os.Rename(file.Name(), executable); err != nil {
		return fmt.Errorf("move update into place: %w", err)
	}

	return nil
}

func showDialog(message string, acceptLabel string, rejectLabel string) bool {
	nativeMessage := C.CString(message)
	defer C.free(unsafe.Pointer(nativeMessage))

	nativeAccept := C.CString(acceptLabel)
	defer C.free(unsafe.Pointer(nativeAccept))

	var nativeReject *C.char
	if rejectLabel != "" {
		nativeReject = C.CString(rejectLabel)
		defer C.free(unsafe.Pointer(nativeReject))
	}

	return C.linux_show_dialog(nativeMessage, nativeAccept, nativeReject) != 0
}
