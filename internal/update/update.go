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

type release struct {
	TagName string `json:"tag_name"`
}

func LatestVersion(client *http.Client, releasesURL string, current string) (string, error) {
	isPreRelease := semver.Prerelease(current) != ""

	if isPreRelease {
		return highestVersion(client, releasesURL)
	}

	return versionMarkedLatest(client, releasesURL)
}

func versionMarkedLatest(client *http.Client, releasesURL string) (string, error) {
	var latest release
	if err := fetchJSON(client, releasesURL+"/latest", &latest); err != nil {
		return "", fmt.Errorf("fetch latest release: %w", err)
	}

	return latest.TagName, nil
}

func highestVersion(client *http.Client, releasesURL string) (string, error) {
	var releases []release
	if err := fetchJSON(client, releasesURL+"?per_page=100", &releases); err != nil {
		return "", fmt.Errorf("fetch releases: %w", err)
	}

	highest := ""
	for _, release := range releases {
		if semver.Compare(release.TagName, highest) > 0 {
			highest = release.TagName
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
