package update

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"golang.org/x/mod/semver"
)

const (
	ReleasesURL        = "https://api.github.com/repos/morber11/pls-rember-daily/releases"
	ReleasePageURL     = "https://github.com/morber11/pls-rember-daily/releases/tag/"
	ReleaseDownloadURL = "https://github.com/morber11/pls-rember-daily/releases/download/"
)

// wow look a random comment so we can add another commit for update testing
// set at build time with -ldflags "-X plsremberdaily/internal/update.Version=v1.2.3"
var Version string

type Release struct {
	TagName    string `json:"tag_name"`
	PreRelease bool   `json:"prerelease"`
}

func LatestRelease(client *http.Client, releasesURL string, current string) (Release, error) {
	isPreRelease := semver.Prerelease(current) != ""

	if isPreRelease {
		return highestRelease(client, releasesURL)
	}

	return releaseMarkedLatest(client, releasesURL)
}

func AvailableMessage(latest Release) string {
	if latest.PreRelease {
		return "A new pre-release version is available! (" + latest.TagName + ")"
	}

	return "A new version is available! (" + latest.TagName + ")"
}

func releaseMarkedLatest(client *http.Client, releasesURL string) (Release, error) {
	var latest Release
	if err := fetchJSON(client, releasesURL+"/latest", &latest); err != nil {
		return Release{}, fmt.Errorf("fetch latest release: %w", err)
	}

	return latest, nil
}

func highestRelease(client *http.Client, releasesURL string) (Release, error) {
	var releases []Release
	if err := fetchJSON(client, releasesURL+"?per_page=100", &releases); err != nil {
		return Release{}, fmt.Errorf("fetch releases: %w", err)
	}

	var highest Release
	for _, release := range releases {
		if semver.Compare(release.TagName, highest.TagName) > 0 {
			highest = release
		}
	}

	return highest, nil
}

func fetchJSON(client *http.Client, url string, target any) error {
	response, err := client.Get(url)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return errors.New(response.Status)
	}

	return json.NewDecoder(response.Body).Decode(target)
}

func IsNewer(current string, latest string) (bool, error) {
	for _, version := range []string{current, latest} {
		if !semver.IsValid(version) {
			return false, fmt.Errorf("invalid version %q", version)
		}
	}

	return semver.Compare(latest, current) > 0, nil
}
