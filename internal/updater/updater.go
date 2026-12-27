// Package updater checks for new SMBLens releases on GitHub.
// It is best-effort: any failure returns an error that the caller treats as "no info".
package updater

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"smblens/internal/version"
)

const (
	releasesURL = "https://api.github.com/repos/asmadeusx/SMBLens/releases/latest"
	timeout     = 5 * time.Second
)

// Result is the outcome of an update check.
type Result struct {
	Current   string `json:"current"`
	Latest    string `json:"latest"`
	URL       string `json:"url"`
	Available bool   `json:"available"`
}

// githubRelease is the subset of fields we need from the GitHub API response.
type githubRelease struct {
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
}

// Latest queries GitHub for the newest release and compares it to current.
// Returns an error on any failure; the caller should hide the badge in that case.
func Latest(current string) (Result, error) {
	return latestFromURL(current, releasesURL)
}

func latestFromURL(current, url string) (Result, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "SMBLens-UpdateChecker/"+version.Version)

	c := &http.Client{Timeout: timeout}
	resp, err := c.Do(req)
	if err != nil {
		return Result{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Result{}, fmt.Errorf("status %d", resp.StatusCode)
	}

	var rel githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return Result{}, err
	}
	latest := strings.TrimPrefix(strings.TrimSpace(rel.TagName), "v")
	if latest == "" || rel.HTMLURL == "" {
		return Result{}, fmt.Errorf("empty release info")
	}
	prerelease := strings.Contains(latest, "-")

	return Result{
		Current:   current,
		Latest:    latest,
		URL:       rel.HTMLURL,
		Available: !prerelease && isNewer(latest, current),
	}, nil
}

// isNewer returns true if a > b (semver-style: major.minor.patch).
func isNewer(a, b string) bool {
	ai := parseVersion(a)
	bi := parseVersion(b)
	for i := 0; i < 3; i++ {
		if ai[i] != bi[i] {
			return ai[i] > bi[i]
		}
	}
	return false
}

func parseVersion(v string) [3]int {
	var out [3]int
	parts := strings.SplitN(strings.TrimPrefix(strings.TrimSpace(v), "v"), ".", 3)
	for i := 0; i < 3 && i < len(parts); i++ {
		// strip pre-release/build suffix (e.g. "2-beta" -> "2")
		s := parts[i]
		if j := strings.IndexAny(s, "-+"); j >= 0 {
			s = s[:j]
		}
		if n, err := strconv.Atoi(s); err == nil {
			out[i] = n
		}
	}
	return out
}
