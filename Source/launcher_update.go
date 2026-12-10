package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
)

const (
	launcherReleaseEndpoint = "https://api.github.com/repos/Set5dot0/groundwork-mod-loader/releases/latest"
	launcherReleasesURL     = "https://github.com/Set5dot0/groundwork-mod-loader/releases"
)

func checkLauncherUpdate(client *http.Client, endpoint, runningVersion string) (string, error) {
	running, err := parseLauncherVersion(runningVersion)
	if err != nil {
		return "", err
	}
	request, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return "", err
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("User-Agent", "Groundwork-Mod-Launcher/"+runningVersion)
	response, err := client.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub release check returned HTTP %d", response.StatusCode)
	}

	var release struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&release); err != nil {
		return "", fmt.Errorf("could not read the GitHub release: %w", err)
	}
	if release.Draft || release.Prerelease {
		return "", fmt.Errorf("GitHub did not return a published stable release")
	}
	latest, err := parseLauncherVersion(release.Tag)
	if err != nil {
		return "", err
	}
	if slices.Compare(latest[:], running[:]) <= 0 {
		return "", nil
	}
	return release.Tag, nil
}

func parseLauncherVersion(version string) ([3]uint64, error) {
	var numbers [3]uint64
	parts := strings.Split(strings.TrimPrefix(version, "v"), ".")
	if len(parts) != len(numbers) {
		return numbers, fmt.Errorf("invalid launcher version %q", version)
	}
	for i, part := range parts {
		number, err := strconv.ParseUint(part, 10, 32)
		if err != nil || strconv.FormatUint(number, 10) != part {
			return numbers, fmt.Errorf("invalid launcher version %q", version)
		}
		numbers[i] = number
	}
	return numbers, nil
}
