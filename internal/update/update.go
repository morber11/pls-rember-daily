package update

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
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
	currentParts, err := parseVersion(current)
	if err != nil {
		return false, err
	}

	latestParts, err := parseVersion(latest)
	if err != nil {
		return false, err
	}

	return slices.Compare(latestParts[:], currentParts[:]) > 0, nil
}

func parseVersion(version string) ([3]int, error) {
	var parts [3]int

	rest, found := strings.CutPrefix(version, "v")
	fields := strings.Split(rest, ".")
	if !found || len(fields) != len(parts) {
		return parts, fmt.Errorf("invalid version %q", version)
	}

	for i, field := range fields {
		number, err := strconv.Atoi(field)
		if err != nil {
			return parts, fmt.Errorf("invalid version %q", version)
		}

		parts[i] = number
	}

	return parts, nil
}
