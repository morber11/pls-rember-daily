//go:build windows

package windows

import (
	"fmt"
	"net/http"
	"time"

	xwindows "golang.org/x/sys/windows"

	"plsremberdaily/internal/update"
)

const updateCheckTimeout = 30 * time.Second

func Update() error {
	client := &http.Client{Timeout: updateCheckTimeout}

	latest, err := update.LatestRelease(client, update.ReleasesURL, update.Version)
	if err != nil {
		return err
	}

	newer, err := update.IsNewer(update.Version, latest.TagName)
	if err != nil {
		return err
	}

	if !newer || !AskToUpdate(latest) {
		return nil
	}

	verb := xwindows.StringToUTF16Ptr("open")
	page := xwindows.StringToUTF16Ptr(update.ReleasePageURL + latest.TagName)

	if err := xwindows.ShellExecute(0, verb, page, nil, nil, xwindows.SW_SHOWNORMAL); err != nil {
		return fmt.Errorf("open release page: %w", err)
	}

	return nil
}
