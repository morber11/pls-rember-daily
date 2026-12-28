package update

import (
	"encoding/json"
	"fmt"
	"net/http"

	"golang.org/x/mod/semver"
)

const (
	LatestReleaseURL         = "https://api.github.com/repos/morber11/pls-rember-daily/releases/latest"
	LatestReleasePageURL     = "https://github.com/morber11/pls-rember-daily/releases/latest"
	LatestReleaseDownloadURL = "https://github.com/morber11/pls-rember-daily/releases/latest/download/"
)

// wow look a random comment so we can add another commit for update testing
// set at build time with -ldflags "-X plsremberdaily/internal/update.Version=v1.2.3"
var Version string

func LatestVersion(client *http.Client, url string) (string, error) {
	response, err := client.Get(url)
	if err != nil {
		return "", fmt.Errorf("fetch latest release: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("fetch latest release: %s", response.Status)
	}

	var latest struct {
		TagName string `json:"tag_name"`
	}

	if err := json.NewDecoder(response.Body).Decode(&latest); err != nil {
		return "", fmt.Errorf("decode latest release: %w", err)
	}

	return latest.TagName, nil
}

func IsNewer(current string, latest string) (bool, error) {
	for _, version := range []string{current, latest} {
		if !semver.IsValid(version) {
			return false, fmt.Errorf("invalid version %q", version)
		}
	}

	return semver.Compare(latest, current) > 0, nil
}
