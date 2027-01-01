//go:build windows

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestPanelIdentityAndRecovery(t *testing.T) {
	g := pluginTestGame(t)
	for p, data := range map[string]string{
		"winhttp.dll":                            "fixture",
		"doorstop_config.ini":                    "[General]\ntarget_assembly=KeeperLoader/core/KeeperLoader.Bootstrap.dll",
		"KeeperLoader/core/KeeperLoader.API.dll": "fixture",
		"KeeperLoader/state/game.json":           `{"gameId":"graveyard-keeper","keeperLoaderVersion":"0.8.1"}`,
	} {
		if e := writeAtomic(filepath.Join(g.GameDirectory, p), []byte(data), 0644); e != nil {
			t.Fatal(e)
		}
	}
	list := func() LibraryState { return library([]*GameInfo{g}, 0) }
	if st := list(); !st.Ready || st.Runtime != "0.8.1" || len(st.Mods) != 0 {
		t.Fatal(st)
	}
	for _, id := range []string{"example.test", "example.test-plus"} {
		zip := filepath.Join(t.TempDir(), "test.zip")
		writeTestModPackage(t, zip, id, "1.0.0", g.GameID)
		m, _, err := installModPackage(g, zip)
		if err != nil {
			t.Fatal(err)
		}
		writeTestModPackage(t, zip, id, "1.1.0", g.GameID)
		if _, _, err = updateModPackage(g, m, zip); err != nil {
			t.Fatal(err)
		}
	}
	st := list()
	if len(st.Mods) != 2 || st.Mods[0].Previous != "1.0.0" || st.Mods[1].Previous != "1.0.0" {
		t.Fatal(st)
	}
	for range 2 {
		if _, e := flip(g, "example.test-plus", false); e != nil {
			t.Fatal(e)
		}
	}
	m, e := selection(g, "example.test")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = uninstallMod(g, m); e != nil {
		t.Fatal(e)
	}
	if _, e = flip(g, "example.test", true); e == nil {
		t.Fatal("stale selection accepted")
	}
	st = list()
	if len(st.Mods) != 1 || st.Mods[0].Enabled || st.Mods[0].Previous != "1.0.0" {
		t.Fatal(st)
	}
	m, e = selection(g, "example.test-plus")
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e = restorePreviousMod(g, m); e != nil {
		t.Fatal(e)
	}
	st = list()
	if st.Mods[0].Version != "1.0.0" || st.Mods[0].Enabled {
		t.Fatal(st)
	}
}
func TestPanelArchitecture(t *testing.T) {
	if st := library(nil, -1); st.Ready || st.Mods == nil || st.Games == nil {
		t.Fatal(st)
	}
	g := pluginTestGame(t)
	g.Architecture = "arm64"
	if !strings.Contains(library([]*GameInfo{g}, 0).Warning, "Unsupported") {
		t.Fatal("missing architecture warning")
	}
	if _, err := enableLoader(g); err == nil {
		t.Fatal("accepted arm64")
	}
}
func TestPreventConflictingLoaderIDs(t *testing.T) {
	g := pluginTestGame(t)
	if err := writeAtomic(filepath.Join(g.GameDirectory, "KeeperLoader", "state", "game.json"), []byte(`{"gameId":"graveyard-keeper","keeperLoaderVersion":"0.8.0"}`), 0644); err != nil {
		t.Fatal(err)
	}
	writePluginTestRecord(t, g, "author.plugin", false, nil)
	zip := filepath.Join(t.TempDir(), "plugin.zip")
	writeTestModPackage(t, zip, "author.plugin", "1.1.0", g.GameID)
	if _, _, e := installModPackage(g, zip); e == nil || !strings.Contains(e.Error(), "BepInEx") {
		t.Fatal(e)
	}
	writePluginTestRecord(t, g, "author.plugin", true, nil)
	if _, e := selection(g, "author.plugin"); e == nil {
		t.Fatal("ambiguous action allowed")
	}
}
