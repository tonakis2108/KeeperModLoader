package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReleaseHistory(t *testing.T) {
	notes := releaseNotes()
	if len(notes) < 21 || notes[0].Version != loaderVersion || notes[len(notes)-1].Version != "0.4.1" {
		t.Fatal("missing or stale release history")
	}
	var last [4]int
	for i, n := range notes {
		v, err := parseVersion(n.Version)
		if err != nil || i > 0 && compareVersion(last, v) <= 0 {
			t.Fatalf("unexpected release order at %q", n.Version)
		}
		if strings.TrimSpace(n.Title) == "" || len(n.Changes) == 0 {
			t.Fatal(n.Version)
		}
		for _, item := range n.Changes {
			if strings.TrimSpace(item) == "" {
				t.Fatal("empty change", n.Version)
			}
		}
		last = v
	}
}
func TestChangelogVersionSequence(t *testing.T) {
	dir := t.TempDir()
	for _, step := range []struct {
		version     string
		prior, want bool
	}{
		{"0.9.4", false, false}, {"0.9.4", true, false}, {"0.9.5", false, true},
		{"0.9.5", true, false}, {"0.9.10", true, true}, {"0.9.8", true, false},
		{"0.9.10", false, false}, {"1.0.0", false, true}, {"1.0.0", false, false},
	} {
		if got := claimRelease(dir, step.version, step.prior); got != step.want {
			t.Fatalf("%s got %t", step.version, got)
		}
	}
}
func TestChangelogFirstUpgrade(t *testing.T) {
	for _, source := range []string{"clean", "update", "preferences", "receipt", "runtime"} {
		t.Run(source, func(t *testing.T) {
			t.Setenv("LOCALAPPDATA", t.TempDir())
			var games []*GameInfo
			switch source {
			case "receipt":
				recordUpdate("manager.exe", "Previous release")
			case "preferences":
				if err := writeAtomic(filepath.Join(filepath.Dir(managerUpdatesDir()), "manager.json"), []byte("{}"), 0600); err != nil {
					t.Fatal(err)
				}
			case "runtime":
				g := &GameInfo{GameDirectory: t.TempDir()}
				games = []*GameInfo{g}
				if err := writeAtomic(filepath.Join(g.GameDirectory, "KeeperLoader", "state", "game.json"), []byte(`{"keeperLoaderVersion":"0.9.3"}`), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if startupChangelog(source == "update", games) != (source != "clean") {
				t.Fatal("wrong first launch behavior")
			}
			if startupChangelog(true, games) || startupChangelog(false, games) {
				t.Fatal("repeated notice")
			}
		})
	}
}
func TestChangelogConcurrentLaunch(t *testing.T) {
	dir := t.TempDir()
	results := make(chan bool, 12)
	for i := 0; i < cap(results); i++ {
		go func() { results <- claimRelease(dir, loaderVersion, true) }()
	}
	count := 0
	for i := 0; i < cap(results); i++ {
		if <-results {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("expected one notice, got %d", count)
	}
}
func TestChangelogUnavailableStorage(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(dir, []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	if claimRelease(dir, loaderVersion, true) || claimRelease(filepath.Dir(dir), "../invalid", true) {
		t.Fatal("unsafe or unwritable marker location")
	}
	if len(releaseNotes()) == 0 {
		t.Fatal("manual notes unavailable")
	}
}
