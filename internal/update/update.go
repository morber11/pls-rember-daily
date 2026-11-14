package update

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"

	"plsremberdaily/internal/filemode"
)

const LatestReleaseURL = "https://api.github.com/repos/morber11/pls-rember-daily/releases/latest"

// set at build time with -ldflags "-X plsremberdaily/internal/update.Version=v1.2.3"
var Version string

type Release struct {
	Version     string
	DownloadURL string
	SHA256      []byte
}

type githubRelease struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
		Digest             string `json:"digest"`
	} `json:"assets"`
}

func Latest(client *http.Client, url string, assetName string) (Release, error) {
	response, err := client.Get(url)
	if err != nil {
		return Release{}, fmt.Errorf("fetch latest release: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("fetch latest release: %s", response.Status)
	}

	var latest githubRelease
	if err := json.NewDecoder(response.Body).Decode(&latest); err != nil {
		return Release{}, fmt.Errorf("decode latest release: %w", err)
	}

	for _, asset := range latest.Assets {
		if asset.Name != assetName {
			continue
		}

		digest, found := strings.CutPrefix(asset.Digest, "sha256:")
		sum, err := hex.DecodeString(digest)
		if !found || err != nil || len(sum) != sha256.Size {
			return Release{}, fmt.Errorf("release asset %s has no sha256 digest", assetName)
		}

		return Release{
			Version:     latest.TagName,
			DownloadURL: asset.BrowserDownloadURL,
			SHA256:      sum,
		}, nil
	}

	return Release{}, fmt.Errorf("release %s has no asset %s", latest.TagName, assetName)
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

func Download(client *http.Client, release Release, path string) error {
	response, err := client.Get(release.DownloadURL)
	if err != nil {
		return fmt.Errorf("download update: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("download update: %s", response.Status)
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, filemode.OwnerReadWriteExecute)
	if err != nil {
		return fmt.Errorf("create update file: %w", err)
	}

	hash := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(file, hash), response.Body)
	closeErr := file.Close()

	if err := errors.Join(copyErr, closeErr); err != nil {
		os.Remove(path)
		return fmt.Errorf("write update: %w", err)
	}

	if !bytes.Equal(hash.Sum(nil), release.SHA256) {
		os.Remove(path)
		return errors.New("downloaded update does not match sha256 digest")
	}

	return nil
}
