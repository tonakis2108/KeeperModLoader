package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"keeperloader/internal/art"
)

type Tile struct {
	Nexus                                                string
	ID, Name, Version, Mode, Status, Thumbnail, Previous string
	Enabled                                              bool
}
type LibraryState struct {
	ManagerPath, ManagerStatus                  string
	Proxy, LogTime, BepLogTime                 string
	Repairable                                 bool
	Games                                      []string
	Selected                                   int
	Version, Runtime, Architecture, Warning    string
	Ready, Compat, Owned, Steam, Safe, Running bool
	Mods                                       []Tile
}

func backupVersions(g *GameInfo) map[string]string {
	versions := map[string]string{}
	for _, dir := range []string{"mods", "bepinex"} {
		times := map[string]time.Time{}
		root := filepath.Join(g.GameDirectory, "KeeperLoader", "backup", dir)
		list, _ := os.ReadDir(root)
		for _, entry := range list {
			if !entry.IsDir() {
				continue
			}
			path := filepath.Join(root, entry.Name())
			if dir == "bepinex" {
				r, e := readPluginRecord(path)
				if e == nil && r.GameID == g.GameID {
					versions[bepMode+"/"+r.Plugin.ID] = r.Plugin.Version
				}
			} else {
				data, e := os.ReadFile(filepath.Join(path, "keepermod.json"))
				var m ModManifest
				if e != nil || json.Unmarshal(data, &m) != nil || strings.EqualFold(m.EntryMode, legacyExternalPluginMode) {
					continue
				}
				info, e := entry.Info()
				key := "native/" + strings.ToLower(m.ID)
				if e == nil && info.ModTime().After(times[key]) {
					times[key] = info.ModTime()
					versions[key] = m.Version
				}
			}
		}
	}
	return versions
}
func selection(g *GameInfo, id string) (*InstalledMod, error) {
	items, e := installedMods(g)
	if e != nil {
		return nil, e
	}
	matches := 0
	for _, m := range items {
		if strings.EqualFold(m.ID, id) {
			matches++
		}
	}
	if matches > 1 {
		return nil, errors.New("duplicate mod ID found. Resolve the conflicting packages in the classic manager first")
	}
	for _, m := range items {
		if m.ID == id {
			if m.Mode == bepMode {
				e = validateBepSelection(g, m)
			} else {
				e = validateInstalledModPath(g, m)
			}
			if e != nil {
				return nil, e
			}
			return m, nil
		}
	}
	return nil, errors.New("mod list changed. Refresh and select the mod again")
}
func library(games []*GameInfo, which int) LibraryState {
	st := LibraryState{Version: loaderVersion, Selected: which, Mods: []Tile{}, Games: []string{}}
	for _, g := range games {
		st.Games = append(st.Games, g.GameDirectory)
	}
	if !validSelection(which, len(games)) {
		return st
	}
	g := games[which]
	st.Ready = loaderEnabled(g)
	st.Runtime = installedLoaderVersion(g)
	st.Architecture = g.Architecture
	st.Steam = g.SteamAppID == graveyardKeeperSteamAppID
	st.Owned = compatibilityOwned(g)
	st.Compat = compatibilityEnabled(g) && st.Owned
	st.Safe = safeModeNextLaunchRequested(g)
	var e error
	st.Running, e = isProcessRunning(g.ExecutableName)
	if e != nil {
		st.Warning = "Game status unavailable. Close the game before making changes."
	}
	startupStatus(g, &st)
	if !st.Ready {
		return st
	}
	items, e := installedMods(g)
	if e != nil {
		st.Warning = e.Error()
		return st
	}
	prev := backupVersions(g)
	for _, m := range items {
		key := "native/" + strings.ToLower(m.ID)
		if m.Mode == bepMode {
			key = bepMode + "/" + m.ID
		}
		st.Mods = append(st.Mods, Tile{ID: m.ID, Name: m.Name, Version: m.Version, Mode: m.Mode, Status: m.Status, Enabled: m.Enabled, Previous: prev[key], Nexus: listing(m), Thumbnail: art.Cached(artKey(m))})
	}
	return st
}
func flip(g *GameInfo, id string, want bool) (string, error) {
	m, e := selection(g, id)
	if e != nil {
		return "", e
	}
	if m.Enabled == want {
		return m.Name + " is already in that state.", nil
	}
	if _, e = setModEnabled(g, m, want); e != nil {
		return "", e
	}
	state := "disabled"
	if want {
		state = "enabled"
	}
	return fmt.Sprintf("%s %s. Restart the game to apply changes.", m.Name, state), nil
}

func artKey(m *InstalledMod) string { return "v2/" + strings.ToLower(m.Mode+"/"+m.ID) }
func listing(m *InstalledMod) string {
	id := strings.ToLower(m.ID)
	if m.Mode == bepMode {
		if id == "local.keeper.loader" && m.Name == "Keeper Assistant Loader" {
			return "219"
		}
		return map[string]string{"quan2808.gyk.minimap": "201", "com.tsigneri.gk.movefurniture": "178", "p1xel8ted.gyk.ibuildwhereiwant": "60"}[id]
	}
	if strings.EqualFold(m.Mode, "native") {
		return map[string]string{"keeperloader.minimap": "169", "keeperloader.stackable-heavies": "170", "keeperloader.crop-growth-speed": "179", "keepermodloader.crop-growth-speed": "179", "keepermodloader.stackable-heavies": "170"}[id]
	}
	return ""
}
