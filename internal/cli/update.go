package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/pouriyajamshidi/tcping/v3/internal/version"
)

// The GitHub repository the update check asks for the latest release of.
const (
	owner = "pouriyajamshidi"
	repo  = "tcping"
)

// compareVersions compares this build's version with the latest release. A
// pre-release such as 3.0.0-rc1 is older than the 3.0.0 it leads up to. The
// latest release is never a pre-release.
func compareVersions(current, latest string) int {
	current, preRelease, _ := strings.Cut(current, "-")

	parts1 := strings.Split(current, ".")
	parts2 := strings.Split(latest, ".")

	for i := 0; i < len(parts1) && i < len(parts2); i++ {
		n1, _ := strconv.Atoi(parts1[i])
		n2, _ := strconv.Atoi(parts2[i])

		if n1 < n2 {
			return -1
		}

		if n1 > n2 {
			return 1
		}
	}

	if preRelease != "" {
		return -1
	}

	return 0
}

// checkForUpdates checks for newer versions of tcping
func checkForUpdates() {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/latest", owner, repo)

	message, err := updateMessage(url, version.Current)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to check for updates: %s\n", err)
		os.Exit(1)
	}

	fmt.Print(message)
	os.Exit(0)
}

// updateMessage asks url for the latest release and says how the current
// version compares to it.
func updateMessage(url, current string) (string, error) {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}

	client := &http.Client{Timeout: 5 * time.Second}

	// optional (GitHub recommends)
	req.Header.Set("User-Agent", version.UserAgent)

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	release := struct {
		TagName string `json:"tag_name"`
	}{}

	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return "", fmt.Errorf("could not read the release info: %w", err)
	}

	reg := `^v?(\d+\.\d+\.\d+)$`
	latestTagName := release.TagName
	re := regexp.MustCompile(reg)
	m := re.FindStringSubmatch(latestTagName)
	if len(m) == 0 {
		return "", fmt.Errorf("the version name does not match the rule: %s", latestTagName)
	}

	latestVer := m[1]

	comparison := compareVersions(current, latestVer)

	if comparison < 0 {
		return fmt.Sprintf("Found newer version: %s\n"+
			"Please update TCPING from the URL below:\n"+
			"https://github.com/%s/%s/releases/tag/%s\n",
			latestVer, owner, repo, latestTagName), nil
	}

	if comparison > 0 {
		return fmt.Sprintf("Current version %s is newer than the latest release %s\n", current, latestVer), nil
	}

	return fmt.Sprintf("You have the latest version: %s\n", current), nil
}
