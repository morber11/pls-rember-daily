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

	latest, newer, err := update.NewerRelease(client)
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
