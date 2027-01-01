package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/wailsapp/go-webview2/webviewloader"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	wr "github.com/wailsapp/wails/v2/pkg/runtime"
	"keeperloader/internal/art"
)

//go:embed ui
var webFiles embed.FS

type Desktop struct {
	closing atomic.Bool
	mu      sync.Mutex
	ctx     context.Context
	games   []*GameInfo
	index   int
}

func openDesktop() bool {
	if len(os.Args) > 1 && os.Args[1] == "--classic" {
		return false
	}
	if v, e := webviewloader.GetAvailableCoreWebView2BrowserVersionString(""); e != nil || v == "" {
		return false
	}
	ui, _ := fs.Sub(webFiles, "ui")
	d := &Desktop{index: -1}
	return wails.Run(&options.App{
		Title: "KeeperLoader  •  Graveyard Keeper  |  " + loaderVersion + " Preview", Width: 1280, Height: 840, MinWidth: 830, MinHeight: 590,
		BackgroundColour: options.NewRGB(14, 20, 30),
		AssetServer:      &assetserver.Options{Assets: ui},
		Windows:          &windows.Options{Theme: windows.Dark, DisablePinchZoom: true},
		OnStartup:        func(ctx context.Context) { d.mu.Lock(); d.ctx = ctx; d.mu.Unlock() },
		OnBeforeClose: func(context.Context) bool {
			if d.closing.Load() {
				return false
			}
			if !d.mu.TryLock() {
				return true
			}
			d.mu.Unlock()
			return false
		},
		DragAndDrop: &options.DragAndDrop{EnableFileDrop: true},
		Bind:        []interface{}{d},
	}) == nil
}

func (d *Desktop) exitWhenIdle() {
	d.mu.Lock()
	ctx := d.ctx
	d.mu.Unlock()
	wr.Quit(ctx)
}
func (d *Desktop) game() (*GameInfo, error) {
	if !validSelection(d.index, len(d.games)) {
		return nil, errors.New("select Graveyard Keeper in Settings first")
	}
	return d.games[d.index], nil
}
func (d *Desktop) State() LibraryState {
	d.mu.Lock()
	defer d.mu.Unlock()
	st := library(d.games, d.index)
	st.ManagerPath, _ = os.Executable()
	st.ManagerStatus = updateStatus(st.ManagerPath)
	return st
}
func (d *Desktop) ask(title, msg string) bool {
	reply, e := wr.MessageDialog(d.ctx, wr.MessageDialogOptions{Type: wr.QuestionDialog, Title: title, Message: msg, DefaultButton: "No", Buttons: []string{"Yes", "No"}})
	return e == nil && strings.EqualFold(reply, "yes")
}
func (d *Desktop) scan() (string, error) {
	var current string
	if g, e := d.game(); e == nil {
		current = g.GameDirectory
	}
	saved, se := loadRememberedGames()
	found, e := scanSteamGames()
	d.games = mergeGames(found, saved)
	d.index = -1
	for i, g := range d.games {
		if strings.EqualFold(current, g.GameDirectory) {
			d.index = i
		}
	}
	if d.index < 0 && len(d.games) > 0 {
		d.index = 0
	}
	if e != nil {
		return "", e
	}
	if se != nil {
		return "", se
	}
	if len(d.games) == 0 {
		return "No Steam installation found. Choose your game folder.", nil
	}
	return "Steam scan complete.", nil
}
func (d *Desktop) pick(title, pattern string) (string, error) {
	return wr.OpenFileDialog(d.ctx, wr.OpenDialogOptions{Title: title, Filters: []wr.FileFilter{{DisplayName: title, Pattern: pattern}}})
}

func (d *Desktop) importOne(g *GameInfo, id, path string) (string, error) {
	if !loaderEnabled(g) {
		return "", errors.New("install KeeperLoader first")
	}
	var current *InstalledMod
	var e error
	if id != "" {
		current, e = selection(g, id)
		if e != nil {
			return "", e
		}
	}
	if path == "" {
		path, e = d.pick("Mod package", "*.zip;*.rar;*.dll")
		if e != nil || path == "" {
			return "", e
		}
	}
	if len(path) < 3 || !filepath.IsAbs(path) || strings.HasPrefix(path, `\\`) || strings.HasPrefix(path, "//") || strings.Contains(path[2:], ":") {
		return "", errors.New("choose a local file on this PC")
	}
	info, e := os.Lstat(path)
	if e != nil || !info.Mode().IsRegular() {
		return "", errors.New("drop a local ZIP, RAR or DLL file")
	}
	confirm := func(p pluginMetadata, old *InstalledMod, activate bool) bool {
		action := "Install " + p.Name + " " + p.Version + "?"
		if old != nil {
			action = "Update " + old.Name + " from " + old.Version + " to " + p.Version + "?"
		}
		if activate {
			action += "\n\nThis enables bundled BepInEx 5.4.23.5 and previously enabled plugins."
		}
		return d.ask("Confirm BepInEx 5 plugin", action+"\n\n"+p.ID+"\nOnly continue if you trust this publisher and the plugin is for Graveyard Keeper. It runs with the game’s permissions.")
	}
	mod, b, e := importMod(g, path, current, confirm)
	if errors.Is(e, errImportCancelled) {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	msg := mod.Name + " " + mod.Version + " installed."
	if b != "" {
		msg += " Previous version backed up."
	}
	if !mod.Enabled {
		msg += " Still disabled."
	}
	return msg, nil
}

func (d *Desktop) Action(action, id, arg string) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closing.Load() {
		return "", errors.New("manager is closing")
	}
	switch action {
	case "scan":
		return d.scan()
	case "select":
		i, e := strconv.Atoi(arg)
		if e != nil || !validSelection(i, len(d.games)) {
			return "", errors.New("unknown installation")
		}
		d.index = i
		return "Game selected.", nil
	case "browse":
		path, e := wr.OpenDirectoryDialog(d.ctx, wr.OpenDialogOptions{Title: "Choose the Graveyard Keeper game folder"})
		if e != nil || path == "" {
			return "", e
		}
		g, e := detectUnityGame(path)
		if e != nil {
			return "", e
		}
		if !g.Supported || g.GameID != graveyardKeeperGameID {
			return "", errors.New("choose a Graveyard Keeper Unity Mono installation")
		}
		g.SteamAppID = steamAppIDForGameDirectory(g.GameDirectory)
		d.games = mergeGames([]*GameInfo{g}, d.games)
		d.index = 0
		return "Game folder added.", saveRememberedGames(d.games)
	case "classic":
		exe, e := os.Executable()
		if e != nil {
			return "", e
		}
		if e = exec.Command(exe, "--classic").Start(); e != nil {
			return "", e
		}
		d.closing.Store(true)
		go d.exitWhenIdle()
		return "Opening classic manager.", nil
	case "manager":
		path, e := d.pick("Official KeeperLoader update", "*.zip")
		if e != nil || path == "" {
			return "", e
		}
		if !d.ask("Update manager", "Only use a trusted KeeperLoader release ZIP. Replace and restart the manager?") {
			return "", nil
		}
		version, e := stageManagerUpdate(path)
		if e != nil {
			return "", e
		}
		d.closing.Store(true)
		go d.exitWhenIdle()
		return "Restarting KeeperLoader " + version + "…", nil
	}
	g, e := d.game()
	if e != nil {
		return "", e
	}
	base := filepath.Join(g.GameDirectory, "KeeperLoader")
	switch action {
	case "launch":
		if g.SteamAppID != graveyardKeeperSteamAppID {
			return "", errors.New("scan Steam to verify this game before launching")
		}
		_, e = launchGameThroughSteam(g)
		return "Launch requested through Steam.", e
	case "repairStartup":
		if !knownMismatch(g) {
			return "", errors.New("no verified startup mismatch")
		}
		if !d.ask("Repair KeeperLoader startup", "Back up the current winhttp.dll and install the verified "+g.Architecture+" version? This leaves mods, compatibility settings and game saves untouched.") {
			return "", nil
		}
		payload, err := runtimePayloadRoot()
		if err != nil {
			return "", err
		}
		return repairStartup(g, payload)
	case "loader":
		if dirExists(bepRoot(g)) && !compatibilityOwned(g) {
			return "", errors.New("an independent BepInEx installation was found. No files changed")
		}
		_, e = enableLoader(g)
		return "KeeperLoader installed.", e
	case "install", "update":
		return d.importOne(g, id, arg)
	case "enable", "disable":
		return flip(g, id, action == "enable")
	case "compat":
		if !compatibilityEnabled(g) && !d.ask("Enable BepInEx 5", "Activate the bundled runtime and all previously enabled plugins? Only enable plugins you trust. They run with the game’s permissions.") {
			return "", nil
		}
		return enableCompatibility(g)
	case "native":
		return restoreNativeMode(g)
	case "removeCompat":
		if !d.ask("Remove compatibility", "Archive the managed BepInEx runtime and return to native mode?") {
			return "", nil
		}
		return removeCompatibility(g)
	case "removeLoader":
		if !d.ask("Remove KeeperLoader", "Permanently remove the loader, native mods, backups, logs and settings from this game folder? Game saves will remain.") {
			return "", nil
		}
		return disableLoader(g)
	case "safe":
		return setSafeModeNextLaunch(g, !safeModeNextLaunchRequested(g))
	case "saves":
		path, msg, e := persistentDataLocation(g)
		if e != nil {
			return "", e
		}
		return msg, openExplorer(path)
	case "mods", "logs", "backup":
		return "Opened " + action + " folder.", openExplorer(filepath.Join(base, action))
	case "game":
		return "Opened game folder.", openExplorer(g.GameDirectory)
	case "bepFolder":
		return "Opened BepInEx folder.", openExplorer(bepRoot(g))
	case "build":
		folder, e := wr.OpenDirectoryDialog(d.ctx, wr.OpenDialogOptions{Title: "Select compiled native mod folder"})
		if e != nil || folder == "" {
			return "", e
		}
		fields := strings.Split(arg, "\n")
		if len(fields) != 3 || !validPluginID(id) {
			return "", errors.New("invalid package settings")
		}
		out, e := wr.SaveFileDialog(d.ctx, wr.SaveDialogOptions{Title: "Save native mod", DefaultFilename: id + "-" + fields[1] + ".zip", Filters: []wr.FileFilter{{DisplayName: "ZIP file", Pattern: "*.zip"}}})
		if e != nil || out == "" {
			return "", e
		}
		if fileExists(out) {
			return "", errors.New("choose a new output file")
		}
		return "Native ZIP created.", createModPackage(folder, id, fields[0], fields[1], []string{graveyardKeeperGameID}, fields[2], out)
	}
	m, e := selection(g, id)
	if e != nil {
		return "", e
	}
	switch action {
	case "folder":
		return "Opened mod folder.", openExplorer(m.Path)
	case "restore":
		if !d.ask("Restore previous version", "Restore the last backup for "+m.Name+"? The current version will be backed up.") {
			return "", nil
		}
		old, _, e := restorePreviousMod(g, m)
		if e != nil {
			return "", e
		}
		return fmt.Sprintf("Restored %s %s.", old.Name, old.Version), nil
	case "remove":
		warning := "Permanently delete " + m.Name + " and its settings, state and backups?"
		if m.Mode == bepMode {
			warning = "Archive " + m.Name + " and preserve its configuration?"
		}
		if !d.ask("Uninstall mod", warning) {
			return "", nil
		}
		return uninstallMod(g, m)
	case "clear":
		return "Cached thumbnail removed.", art.Clear(artKey(m))
	}
	return "", errors.New("unknown command")
}

// Thumbnail uses a native picker so the web view cannot supply an arbitrary file path.
func (d *Desktop) Thumbnail(id, mode string) (bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closing.Load() {
		return false, errors.New("manager is closing")
	}
	g, err := d.game()
	if err != nil {
		return false, err
	}
	m, err := selection(g, id)
	if err != nil {
		return false, err
	}
	if mode != m.Mode {
		return false, errors.New("loader changed. Refresh first")
	}
	path, err := d.pick("Choose a local thumbnail", "*.png;*.jpg;*.jpeg;*.webp")
	if err != nil || path == "" {
		return false, err
	}
	if err = art.ImportFile(artKey(m), path); err != nil {
		return false, err
	}
	return true, nil
}

// Ready is called after the desktop has rendered its initial state.
func (d *Desktop) Ready() string { return confirmManagerStart() }

func (d *Desktop) Changelog() []ReleaseNote { return releaseNotes() }

func (d *Desktop) ChangelogOnStart(prior bool) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return !d.closing.Load() && startupChangelog(prior, d.games)
}
