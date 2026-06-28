package version

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"time"

	"golang.org/x/mod/semver"
)

const (
	skipCheckEnv = "PHANTOM_NO_UPDATE_CHECK"
	dateLayout   = "2006-01-02T15:04:05Z"
)

var (
	GithubReleasesURL string
)

type Release struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	URL         string  `json:"url"`
	HTMLURL     string  `json:"html_url"`
	TagName     string  `json:"tag_name"`
	Body        string  `json:"body"`
	Prerelease  bool    `json:"prerelease"`
	TarballURL  string  `json:"tarball_url"`
	ZipballURL  string  `json:"zipball_url"`
	CreatedAt   string  `json:"created_at"`
	PublishedAt string  `json:"published_at"`
	Assets      []Asset `json:"assets"`
}

type Asset struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
	Size int    `json:"size"`

	BrowserDownloadURL string `json:"browser_download_url"`
}

func (r *Release) Created() (time.Time, error) {
	return time.Parse(dateLayout, r.CreatedAt)
}

func (r *Release) Published() (time.Time, error) {
	return time.Parse(dateLayout, r.PublishedAt)
}

func CheckForUpdates(client *http.Client, prereleases bool) (*Release, error) {
	releases, err := fetchReleases(client)
	if err != nil {
		return nil, err
	}
	if len(releases) == 0 {
		return nil, nil
	}

	current := canonicalSemver(Version)
	if current == "" {
		current = "v0.0.0"
	}
	for _, release := range releases {
		if release == nil {
			continue
		}
		if release.Prerelease && !prereleases {
			continue
		}
		releaseVersion := canonicalSemver(release.TagName)
		if releaseVersion == "" {
			continue
		}
		if semver.Compare(releaseVersion, current) > 0 {
			return release, nil
		}
	}
	return nil, nil
}

func LatestRelease(client *http.Client, prereleases bool) (*Release, error) {
	releases, err := fetchReleases(client)
	if err != nil {
		return nil, err
	}
	if len(releases) == 0 {
		return nil, nil
	}

	var latest *Release
	var latestVersion string
	for _, release := range releases {
		if release == nil {
			continue
		}
		if release.Prerelease && !prereleases {
			continue
		}
		releaseVersion := canonicalSemver(release.TagName)
		if releaseVersion == "" {
			continue
		}
		if latest == nil || semver.Compare(releaseVersion, latestVersion) > 0 {
			latest = release
			latestVersion = releaseVersion
		}
	}
	return latest, nil
}

func fetchReleases(client *http.Client) ([]*Release, error) {
	skip := os.Getenv(skipCheckEnv)
	if skip != "" || GithubReleasesURL == "" {
		return nil, nil
	}

	if client == nil {
		client = &http.Client{}
	}

	resp, err := client.Get(GithubReleasesURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		return nil, errors.New("API returned non-200 status code")
	}
	releases := []*Release{}
	if err := json.Unmarshal(body, &releases); err != nil {
		return nil, err
	}

	return releases, nil
}
