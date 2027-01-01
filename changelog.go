package main

import (
	_ "embed"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

//go:embed changelog.json
var releaseData []byte

type ReleaseNote struct {
	Version string   `json:"version"`
	Title   string   `json:"title"`
	Changes []string `json:"changes"`
}

func releaseNotes() []ReleaseNote {
	var notes []ReleaseNote
	if json.Unmarshal(releaseData, &notes) != nil {
		return nil
	}
	return notes
}

// A marker per version allows the two interfaces and concurrent manager
// processes to share the decision without rewriting the game settings.
func claimRelease(dir, version string, priorInstall bool) bool {
	current, err := parseVersion(version)
	if err != nil || os.MkdirAll(dir, 0700) != nil {
		return false
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		name, ok := strings.CutSuffix(entry.Name(), ".seen")
		if !ok || entry.IsDir() {
			continue
		}
		prev, err := parseVersion(name)
		if err != nil {
			continue
		}
		if compareVersion(prev, current) >= 0 {
			return false
		}
		priorInstall = true
	}
	// Establish a baseline even for a clean install. If storage is unavailable
	// leave manual access intact instead of opening the dialog on every launch.
	f, err := os.OpenFile(filepath.Join(dir, version+".seen"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return false
	}
	_ = f.Close()
	return priorInstall
}

func startupChangelog(prior bool, games []*GameInfo) bool {
	root := managerUpdatesDir()
	dir := filepath.Join(root, "changelog")
	if fileExists(filepath.Join(dir, loaderVersion+".seen")) {
		return false
	}
	// Pre-0.9.4 versions did not write startup markers. Recognize manual
	// upgrades using existing data before creating a baseline for this user.
	if !prior {
		receipts, _ := filepath.Glob(filepath.Join(root, "manager-*.txt"))
		prior = len(receipts) > 0 || fileExists(filepath.Join(filepath.Dir(root), "manager.json"))
	}
	if !prior {
		current, _ := parseVersion(loaderVersion)
		for _, game := range games {
			if version, e := parseVersion(installedLoaderVersion(game)); e == nil && compareVersion(version, current) < 0 {
				prior = true
				break
			}
		}
	}
	return claimRelease(dir, loaderVersion, prior)
}
