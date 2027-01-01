//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
)

type gameListModel struct {
	walk.ListModelBase
	items []*GameInfo
}

func (m *gameListModel) ItemCount() int { return len(m.items) }
func (m *gameListModel) Value(index int) interface{} {
	if index < 0 || index >= len(m.items) {
		return ""
	}
	return m.items[index].String()
}
func (m *gameListModel) reset(items []*GameInfo) { m.items = items; m.PublishItemsReset() }

type modListModel struct {
	walk.ListModelBase
	items []*InstalledMod
}

func (m *modListModel) ItemCount() int { return len(m.items) }
func (m *modListModel) Value(index int) interface{} {
	if index < 0 || index >= len(m.items) {
		return ""
	}
	return m.items[index].String()
}
func (m *modListModel) reset(items []*InstalledMod) { m.items = items; m.PublishItemsReset() }

type application struct {
	mw      *walk.MainWindow
	list    *walk.ListBox
	log     *walk.TextEdit
	status  *walk.Label
	buttons []*walk.PushButton
	model   *gameListModel
}

func main() {
	if handleManagerUpdateMode() {
		return
	}
	if openDesktop() { return }
	app := &application{model: &gameListModel{}}
	var scanButton, addButton, managerUpdateButton, enableButton, disableButton, manageButton, savesButton, launchButton *walk.PushButton
	window := MainWindow{
		AssignTo: &app.mw,
		Title:    "KeeperLoader for Graveyard Keeper " + loaderVersion,
		MinSize:  Size{Width: 850, Height: 580},
		Size:     Size{Width: 980, Height: 650},
		Layout:   VBox{MarginsZero: false, Spacing: 8},
		Children: []Widget{
			Label{Text: "KeeperLoader for Graveyard Keeper", Font: Font{Family: "Segoe UI", PointSize: 16, Bold: true}},
			Label{Text: "Manage KeeperLoader and BepInEx 5 mods for Graveyard Keeper"},
			ListBox{AssignTo: &app.list, Model: app.model, MultiSelection: false, MinSize: Size{Height: 290}},
			Composite{Layout: HBox{MarginsZero: true, Spacing: 7}, Children: []Widget{
				PushButton{AssignTo: &scanButton, Text: "Scan Steam", OnClicked: func() { app.scanSteam() }},
				PushButton{AssignTo: &addButton, Text: "Add game…", OnClicked: func() { app.addGame() }},
				PushButton{Text: "Changelog", OnClicked: func() { showClassicChangelog(app.mw) }},
				PushButton{AssignTo: &managerUpdateButton, Text: "Install manager update…", OnClicked: func() { app.installManagerUpdate() }},
				HSpacer{},
			}},
			Composite{Layout: HBox{MarginsZero: true, Spacing: 7}, Children: []Widget{
				HSpacer{},
				PushButton{AssignTo: &launchButton, Text: "Launch through Steam", OnClicked: func() { app.launchSelected() }},
				PushButton{AssignTo: &enableButton, Text: "Install / update KeeperLoader", MinSize: Size{Width: 205}, OnClicked: func() { app.enableSelected() }},
				PushButton{AssignTo: &disableButton, Text: "Remove selected", OnClicked: func() { app.disableSelected() }},
				PushButton{AssignTo: &manageButton, Text: "Manage mods…", OnClicked: func() { app.manageSelected() }},
				PushButton{AssignTo: &savesButton, Text: "Open saves", OnClicked: func() { app.openSaves() }},
			}},
			Label{Text: "Activity"},
			TextEdit{AssignTo: &app.log, ReadOnly: true, VScroll: true, MinSize: Size{Height: 115}, Text: "Ready."},
			Label{AssignTo: &app.status, Text: "Select your Graveyard Keeper installation."},
		},
	}
	if err := window.Create(); err != nil {
		walk.MsgBox(nil, "KeeperLoader", err.Error(), walk.MsgBoxIconError)
		return
	}
	app.buttons = []*walk.PushButton{scanButton, addButton, managerUpdateButton, launchButton, enableButton, disableButton, manageButton, savesButton}
	if remembered, rememberErr := loadRememberedGames(); rememberErr != nil {
		app.appendLog("Could not load remembered game locations: " + rememberErr.Error())
	} else {
		app.model.reset(remembered)
	}
	app.mw.Starting().Once(func() {
		msg := confirmManagerStart()
		if msg != "" {
			app.appendLog(msg)
		}
		prior := msg != "" || fileExists(managerSettingsPath())
		app.scanSteam()
		if startupChangelog(prior, app.model.items) {
			app.mw.Synchronize(func() { showClassicChangelog(app.mw) })
		}
	})
	app.mw.Run()
}

func (app *application) appendLog(message string) {
	app.log.AppendText("\r\n" + time.Now().Format("15:04:05") + "  " + message)
}

func (app *application) setBusy(busy bool, message string) {
	for _, button := range app.buttons {
		button.SetEnabled(!busy)
	}
	app.list.SetEnabled(!busy)
	app.status.SetText(message)
}

func (app *application) selectedGames() []*GameInfo {
	index := app.list.CurrentIndex()
	if !validSelection(index, len(app.model.items)) {
		walk.MsgBox(app.mw, "No game selected", "Select at least one game first.", walk.MsgBoxIconInformation)
		return nil
	}
	return []*GameInfo{app.model.items[index]}
}

func mergeGames(existing, added []*GameInfo) []*GameInfo {
	indexes := map[string]int{}
	var result []*GameInfo
	for _, list := range [][]*GameInfo{existing, added} {
		for _, game := range list {
			key := strings.ToLower(game.GameDirectory)
			if index, exists := indexes[key]; exists {
				if result[index].SteamAppID == "" && game.SteamAppID != "" {
					result[index].SteamAppID = game.SteamAppID
				}
				continue
			}
			indexes[key] = len(result)
			result = append(result, game)
		}
	}
	return result
}

func (app *application) scanSteam() {
	app.setBusy(true, "Scanning Steam libraries…")
	go func() {
		games, err := scanSteamGames()
		app.mw.Synchronize(func() {
			if err != nil {
				app.appendLog("Scan failed: " + err.Error())
				app.setBusy(false, "Steam scan failed.")
				return
			}
			app.model.reset(mergeGames(app.model.items, games))
			if len(app.model.items) == 1 {
				app.list.SetCurrentIndex(0)
			}
			if saveErr := saveRememberedGames(app.model.items); saveErr != nil {
				app.appendLog("Could not remember game locations: " + saveErr.Error())
			}
			if len(games) == 0 {
				app.appendLog("Steam scan did not find Graveyard Keeper.")
				app.setBusy(false, "Graveyard Keeper was not found. Use Add game… to select its folder.")
			} else {
				app.appendLog("Steam scan found Graveyard Keeper. Select Install / update KeeperLoader to continue.")
				app.setBusy(false, "Graveyard Keeper found. Install or update KeeperLoader when ready.")
			}
		})
	}()
}

func (app *application) addGame() {
	dialog := new(walk.FileDialog)
	dialog.Title = "Select the Graveyard Keeper game folder"
	accepted, err := dialog.ShowBrowseFolder(app.mw)
	if err != nil {
		walk.MsgBox(app.mw, "Folder selection failed", err.Error(), walk.MsgBoxIconError)
		return
	}
	if !accepted {
		return
	}
	game, err := detectUnityGame(dialog.FilePath)
	if err != nil {
		walk.MsgBox(app.mw, "Game not detected", err.Error(), walk.MsgBoxIconWarning)
		return
	}
	if !game.Supported {
		walk.MsgBox(app.mw, "Unsupported Unity game", game.Reason, walk.MsgBoxIconWarning)
		return
	}
	if game.GameID != graveyardKeeperGameID {
		walk.MsgBox(app.mw, "Wrong game", "The selected folder is not a Graveyard Keeper installation.", walk.MsgBoxIconWarning)
		return
	}
	game.SteamAppID = steamAppIDForGameDirectory(game.GameDirectory)
	app.model.reset(mergeGames(app.model.items, []*GameInfo{game}))
	if err = saveRememberedGames(app.model.items); err != nil {
		app.appendLog("Could not remember game locations: " + err.Error())
	}
	app.appendLog("Added " + game.ProcessName + ".")
}

func (app *application) launchSelected() {
	games := app.selectedGames()
	if len(games) != 1 {
		return
	}
	game := games[0]
	if running, err := isProcessRunning(game.ExecutableName); err == nil && running {
		walk.MsgBox(app.mw, "Game already running", game.ProcessName+" is already running.", walk.MsgBoxIconInformation)
		return
	}
	uri, err := launchGameThroughSteam(game)
	if err != nil {
		walk.MsgBox(app.mw, "Steam launch unavailable", err.Error()+"\r\n\r\nUse Scan Steam to refresh Steam metadata. Games installed outside Steam cannot use this action.", walk.MsgBoxIconWarning)
		return
	}
	app.model.PublishItemsReset()
	app.appendLog("Requested Steam launch for " + game.ProcessName + " (App ID " + game.SteamAppID + "). " + uri)
}

func (app *application) enableSelected() {
	games := app.selectedGames()
	if len(games) == 0 {
		return
	}
	app.setBusy(true, "Enabling or updating KeeperLoader…")
	go func() {
		for _, game := range games {
			backup, err := enableLoader(game)
			app.mw.Synchronize(func() {
				if err != nil {
					app.appendLog("Could not enable " + game.ProcessName + ": " + err.Error())
				} else {
					app.appendLog("Enabled/updated " + game.ProcessName + " to KeeperLoader " + loaderVersion + ". Original bootstrap backup: " + backup)
				}
			})
		}
		app.mw.Synchronize(func() { app.model.PublishItemsReset(); app.setBusy(false, "Enable/update operation completed.") })
	}()
}

func (app *application) disableSelected() {
	games := app.selectedGames()
	if len(games) == 0 {
		return
	}
	if walk.MsgBox(app.mw, "Confirm complete removal", fmt.Sprintf("Permanently remove KeeperLoader from %d selected game(s)?\r\n\r\nThis deletes only KeeperLoader's game-folder files: the loader core, installed mods, configuration, state, logs, backups, and KeeperLoader bootstrap files. Original pre-loader bootstrap files are restored when available. The game installation and game saves are not touched.\r\n\r\nThis cannot be undone.", len(games)), walk.MsgBoxYesNo|walk.MsgBoxIconWarning) != walk.DlgCmdYes {
		return
	}
	app.setBusy(true, "Removing KeeperLoader…")
	go func() {
		for _, game := range games {
			message, err := disableLoader(game)
			app.mw.Synchronize(func() {
				if err != nil {
					app.appendLog("Could not remove KeeperLoader from " + game.ProcessName + ": " + err.Error())
				} else {
					app.appendLog(game.ProcessName + ": " + message)
				}
			})
		}
		app.mw.Synchronize(func() { app.model.PublishItemsReset(); app.setBusy(false, "Removal operation completed.") })
	}()
}

func (app *application) manageSelected() {
	games := app.selectedGames()
	if len(games) != 1 {
		return
	}
	if !loaderEnabled(games[0]) {
		walk.MsgBox(app.mw, "KeeperLoader inactive", "Enable KeeperLoader for this game first.", walk.MsgBoxIconInformation)
		return
	}
	showModManager(app.mw, games[0])
	app.model.PublishItemsReset()
}

func (app *application) openSaves() {
	games := app.selectedGames()
	if len(games) != 1 {
		return
	}
	path, message, err := persistentDataLocation(games[0])
	if err == nil {
		err = openExplorer(path)
	}
	if err != nil {
		walk.MsgBox(app.mw, "Save-data location", err.Error(), walk.MsgBoxIconError)
		return
	}
	app.appendLog(message + " " + path)
}

func (app *application) installManagerUpdate() {
	dialog := &walk.FileDialog{
		Title:  "Select KeeperLoader Windows artifact ZIP",
		Filter: "KeeperLoader Windows artifact (*.zip)|*.zip",
	}
	accepted, err := dialog.ShowOpen(app.mw)
	if err != nil || !accepted {
		if err != nil {
			walk.MsgBox(app.mw, "Manager update", err.Error(), walk.MsgBoxIconError)
		}
		return
	}
	if walk.MsgBox(app.mw, "Update manager", "Only use a trusted KeeperLoader release ZIP. Replace and restart the manager?", walk.MsgBoxYesNo|walk.MsgBoxIconQuestion) != walk.DlgCmdYes {
		return
	}
	app.setBusy(true, "Validating manager update…")
	_, err = stageManagerUpdate(dialog.FilePath)
	if err != nil {
		app.setBusy(false, "Manager update rejected.")
		walk.MsgBox(app.mw, "Manager update rejected", err.Error(), walk.MsgBoxIconError)
		return
	}
	app.mw.Close()
}

func showModManager(owner walk.Form, game *GameInfo) {
	model := &modListModel{}
	mods, _ := installedMods(game)
	model.reset(mods)
	var dlg *walk.Dialog
	var list *walk.ListBox
	var status *walk.Label
	var installButton, toggleButton, updateButton, restoreButton, uninstallButton, safeModeButton, packageButton, openButton, closeButton *walk.PushButton
	refresh := func() { items, _ := installedMods(game); model.reset(items) }
	chooseMod := func(current *InstalledMod) {
		title := "Install a KeeperLoader or BepInEx 5 mod"
		if current != nil {
			title = "Choose an update for " + current.Name
		}
		picker := &walk.FileDialog{Title: title, Filter: modFileFilter}
		ok, err := picker.ShowOpen(dlg)
		if err != nil {
			status.SetText(err.Error())
			return
		}
		if !ok {
			return
		}
		status.SetText("Checking file layout, plugin details and dependencies…")
		approve := func(plugin pluginMetadata, previous *InstalledMod, activate bool) bool {
			action := fmt.Sprintf("Install %s %s?", plugin.Name, plugin.Version)
			if previous != nil {
				action = fmt.Sprintf("Update %s from %s to %s?", previous.Name, previous.Version, plugin.Version)
				if !previous.Enabled {
					action += " It will stay disabled."
				}
			}
			msg := action + "\r\n\r\nBepInEx 5  •  " + plugin.ID
			if activate {
				msg += "\r\n\r\nThis will enable bundled BepInEx 5.4.23.5 and any previously enabled plugins. See runtime/compatibility/NOTICE.txt for licences."
			}
			msg += "\r\n\r\nContinue only if you trust the publisher and the mod is for Graveyard Keeper. Plugins run with the game’s permissions."
			answer := make(chan bool, 1)
			dlg.Synchronize(func() {
				dlg.SetEnabled(true)
				ok := walk.MsgBox(dlg, "Confirm BepInEx mod", msg, walk.MsgBoxYesNo|walk.MsgBoxIconWarning|walk.MsgBoxDefButton2) == walk.DlgCmdYes
				dlg.SetEnabled(false)
				if ok {
					status.SetText("Installing " + plugin.Name + "…")
				}
				answer <- ok
			})
			return <-answer
		}
		path := picker.FilePath
		dlg.SetEnabled(false)
		go func() {
			mod, backup, err := importMod(game, path, current, approve)
			dlg.Synchronize(func() {
				dlg.SetEnabled(true)
				if err == errImportCancelled {
					status.SetText("Installation cancelled.")
					return
				}
				if err != nil {
					status.SetText("No mod installed. Check the selected file and its requirements.")
					walk.MsgBox(dlg, "Cannot install mod", err.Error(), walk.MsgBoxIconError)
					return
				}
				refresh()
				result := fmt.Sprintf("%s %s installed.", mod.Name, mod.Version)
				if backup != "" {
					result += " Previous version backed up."
				}
				if !mod.Enabled {
					result += " Still disabled."
				} else if mod.Mode == bepMode {
					result += " Start the game to load it. See BepInEx/LogOutput.log for errors."
				}
				status.SetText(result)
			})
		}()
	}
	decl := Dialog{
		AssignTo: &dlg, Title: "KeeperLoader Mods — " + game.ProcessName, FixedSize: false,
		Size: Size{Width: 900, Height: 540}, MinSize: Size{Width: 720, Height: 440},
		Layout: VBox{Spacing: 8},
		Children: []Widget{
			Label{Text: fmt.Sprintf("%s  |  game id: %s  |  Unity %s %s", game.ExecutableName, game.GameID, game.Backend, game.Architecture)},
			ListBox{AssignTo: &list, Model: model, MinSize: Size{Height: 260}},
			Label{Text: "Close the game, then select Install Mod. Choose a ZIP, RAR or standalone BepInEx 5 DLL. KeeperLoader detects the format."},
			Composite{Layout: HBox{MarginsZero: true, Spacing: 7}, Children: []Widget{
				PushButton{Text: "Enable / repair BepInEx 5…", OnClicked: func() {
					if walk.MsgBox(dlg, "Optional compatibility runtime", "Enable the pinned official BepInEx 5.4.23.5 runtime?\r\n\r\nIts MIT licence and dependency licences are included under runtime/compatibility/NOTICE.txt. KeeperLoader-owned compatibility files will be refreshed. Other BepInEx installations will not be overwritten. Installed plugins and settings are preserved. Native packages remain unchanged.\r\n\r\nPlugins can modify the game or crash it; they are not sandboxed. This feature requires in-game testing.", walk.MsgBoxYesNo|walk.MsgBoxIconWarning) != walk.DlgCmdYes { return }
					message, err := enableCompatibility(game)
					if err != nil { walk.MsgBox(dlg, "Compatibility not enabled", err.Error(), walk.MsgBoxIconError); return }
					refresh(); status.SetText(message)
				}},
				PushButton{Text: "Restore native mode", OnClicked: func() {
					message, err := restoreNativeMode(game)
					if err != nil { walk.MsgBox(dlg, "Native mode", err.Error(), walk.MsgBoxIconError); return }
					refresh(); status.SetText(message)
				}},
				PushButton{Text: "Remove compatibility…", OnClicked: func() {
					if walk.MsgBox(dlg, "Remove compatibility", "Return to native mode and archive the compatibility runtime? Uninstall external plugins first. Its configuration will be preserved in the game folder.", walk.MsgBoxYesNo|walk.MsgBoxIconWarning) != walk.DlgCmdYes { return }
					message, err := removeCompatibility(game)
					if err != nil { walk.MsgBox(dlg, "Compatibility not removed", err.Error(), walk.MsgBoxIconError); return }
					refresh(); status.SetText(message)
				}},
			}},
			Composite{Layout: HBox{MarginsZero: true, Spacing: 7}, Children: []Widget{
				PushButton{AssignTo: &installButton, Text: "Install Mod…", OnClicked: func() { chooseMod(nil) }},
				PushButton{AssignTo: &toggleButton, Text: "Enable / disable selected", OnClicked: func() {
					index := list.CurrentIndex()
					if index < 0 || index >= len(model.items) {
						walk.MsgBox(dlg, "No mod selected", "Select one installed mod first.", walk.MsgBoxIconInformation)
						return
					}
					mod := model.items[index]
					message, toggleErr := setModEnabled(game, mod, !mod.Enabled)
					if toggleErr != nil {
						walk.MsgBox(dlg, "Mod status change failed", toggleErr.Error(), walk.MsgBoxIconError)
						return
					}
					refresh()
					status.SetText(message)
				}},
			}},
			Composite{Layout: HBox{MarginsZero: true, Spacing: 7}, Children: []Widget{
				PushButton{AssignTo: &updateButton, Text: "Update selected…", OnClicked: func() {
					index := list.CurrentIndex()
					if index < 0 || index >= len(model.items) {
						walk.MsgBox(dlg, "No mod selected", "Select one installed mod first.", walk.MsgBoxIconInformation)
						return
					}
					chooseMod(model.items[index])
				}},
				PushButton{AssignTo: &restoreButton, Text: "Restore previous", OnClicked: func() {
					index := list.CurrentIndex()
					if index < 0 || index >= len(model.items) {
						walk.MsgBox(dlg, "No mod selected", "Select one installed mod first.", walk.MsgBoxIconInformation)
						return
					}
					current := model.items[index]
					if walk.MsgBox(dlg, "Restore previous mod version", "Restore the most recent backup of "+current.Name+"?\r\n\r\nConfiguration, state, and saves remain untouched.", walk.MsgBoxYesNo|walk.MsgBoxIconWarning) != walk.DlgCmdYes {
						return
					}
					restored, currentBackup, restoreErr := restorePreviousMod(game, current)
					if restoreErr != nil {
						walk.MsgBox(dlg, "Restore failed", restoreErr.Error(), walk.MsgBoxIconError)
						return
					}
					refresh()
					status.SetText(fmt.Sprintf("Restored %s %s. Replaced version backed up at %s", restored.Name, restored.Version, currentBackup))
				}},
				PushButton{AssignTo: &uninstallButton, Text: "Uninstall selected", OnClicked: func() {
					index := list.CurrentIndex()
					if index < 0 || index >= len(model.items) {
						walk.MsgBox(dlg, "No mod selected", "Select one installed mod first.", walk.MsgBoxIconInformation)
						return
					}
					mod := model.items[index]
					prompt := "Permanently uninstall "+mod.Name+"?\r\n\r\nThe installed mod, its configuration, state, and backups will be deleted. Game saves are not touched.\r\n\r\nThis cannot be undone."
					if mod.Mode == bepMode { prompt = "Uninstall " + mod.Name + "? Its package will be archived outside the plugin scan directory; configuration and backups will be preserved." }
					if walk.MsgBox(dlg, "Confirm uninstall", prompt, walk.MsgBoxYesNo|walk.MsgBoxIconWarning) != walk.DlgCmdYes {
						return
					}
					message, err := uninstallMod(game, mod)
					if err != nil {
						walk.MsgBox(dlg, "Uninstall failed", err.Error(), walk.MsgBoxIconError)
						return
					}
					refresh()
					status.SetText(message)
				}},
			}},
			Composite{Layout: HBox{MarginsZero: true, Spacing: 7}, Children: []Widget{
				PushButton{AssignTo: &safeModeButton, Text: safeModeButtonText(game), OnClicked: func() {
					requested := !safeModeNextLaunchRequested(game)
					message, safeModeErr := setSafeModeNextLaunch(game, requested)
					if safeModeErr != nil {
						walk.MsgBox(dlg, "Safe mode", safeModeErr.Error(), walk.MsgBoxIconError)
						return
					}
					safeModeButton.SetText(safeModeButtonText(game))
					status.SetText(message)
				}},
				PushButton{AssignTo: &packageButton, Text: "Build Mod ZIP…", OnClicked: func() { showPackageBuilder(dlg, game) }},
				PushButton{AssignTo: &openButton, Text: "Open mods folder", OnClicked: func() { _ = openExplorer(filepath.Join(game.GameDirectory, "KeeperLoader", "mods")) }},
				HSpacer{}, PushButton{AssignTo: &closeButton, Text: "Close", OnClicked: func() { dlg.Accept() }},
			}},
			Label{AssignTo: &status, Text: "Ready."},
		},
	}
	_, err := decl.Run(owner)
	_ = installButton
	_ = toggleButton
	_ = updateButton
	_ = restoreButton
	_ = uninstallButton
	_ = safeModeButton
	_ = packageButton
	_ = openButton
	_ = closeButton
	if err != nil {
		walk.MsgBox(owner, "Mod manager", err.Error(), walk.MsgBoxIconError)
	}
}

func safeModeButtonText(game *GameInfo) string {
	if safeModeNextLaunchRequested(game) {
		return "Cancel safe mode request"
	}
	return "Safe mode next launch"
}

func showPackageBuilder(owner walk.Form, game *GameInfo) {
	var dlg *walk.Dialog
	var sourceEdit, idEdit, nameEdit, versionEdit, gamesEdit, minimumEdit, outputEdit *walk.LineEdit
	var createButton, cancelButton *walk.PushButton
	browseSource := func() {
		d := &walk.FileDialog{Title: "Select compiled mod folder"}
		accepted, err := d.ShowBrowseFolder(dlg)
		if err == nil && accepted {
			sourceEdit.SetText(d.FilePath)
		}
	}
	browseOutput := func() {
		d := &walk.FileDialog{Title: "Save KeeperLoader mod package", Filter: "KeeperLoader mod package (*.zip)|*.zip", FilePath: idEdit.Text() + "-" + versionEdit.Text() + ".zip"}
		accepted, err := d.ShowSave(dlg)
		if err == nil && accepted {
			outputEdit.SetText(d.FilePath)
		}
	}
	decl := Dialog{
		AssignTo: &dlg, Title: "Build validated KeeperLoader Mod ZIP", FixedSize: true, Size: Size{Width: 670, Height: 410},
		Layout: VBox{Spacing: 8}, Children: []Widget{
			Composite{Layout: Grid{Columns: 3, Spacing: 7}, Children: []Widget{
				Label{Text: "Compiled mod folder"}, LineEdit{AssignTo: &sourceEdit}, PushButton{Text: "Browse…", OnClicked: browseSource},
				Label{Text: "Mod ID"}, LineEdit{AssignTo: &idEdit}, Label{Text: "letters, numbers, . _ -"},
				Label{Text: "Mod name"}, LineEdit{AssignTo: &nameEdit}, Label{},
				Label{Text: "Version"}, LineEdit{AssignTo: &versionEdit, Text: "1.0.0"}, Label{},
				Label{Text: "Supported game IDs"}, LineEdit{AssignTo: &gamesEdit, Text: game.GameID}, Label{Text: "explicit IDs, comma-separated"},
				Label{Text: "Minimum loader"}, LineEdit{AssignTo: &minimumEdit, Text: "0.3.0"}, Label{},
				Label{Text: "Output ZIP"}, LineEdit{AssignTo: &outputEdit}, PushButton{Text: "Browse…", OnClicked: browseOutput},
			}},
			VSpacer{}, Composite{Layout: HBox{MarginsZero: true}, Children: []Widget{
				HSpacer{}, PushButton{AssignTo: &createButton, Text: "Create ZIP", OnClicked: func() {
					var ids []string
					for _, id := range strings.Split(gamesEdit.Text(), ",") {
						if value := strings.TrimSpace(strings.ToLower(id)); value != "" {
							ids = append(ids, value)
						}
					}
					err := createModPackage(sourceEdit.Text(), idEdit.Text(), nameEdit.Text(), versionEdit.Text(), ids, minimumEdit.Text(), outputEdit.Text())
					if err != nil {
						walk.MsgBox(dlg, "Package creation failed", err.Error(), walk.MsgBoxIconError)
						return
					}
					walk.MsgBox(dlg, "Mod package created", "Created and hashed:\r\n"+outputEdit.Text(), walk.MsgBoxIconInformation)
					dlg.Accept()
				}}, PushButton{AssignTo: &cancelButton, Text: "Cancel", OnClicked: func() { dlg.Cancel() }},
			}},
		},
	}
	_, err := decl.Run(owner)
	_ = createButton
	_ = cancelButton
	if err != nil {
		walk.MsgBox(owner, "Package builder", err.Error(), walk.MsgBoxIconError)
	}
}

func executableDirectory() string {
	path, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(path)
}

func showClassicChangelog(owner walk.Form) {
	var text strings.Builder
	for _, note := range releaseNotes() {
		fmt.Fprintf(&text, "v%s   %s\r\n", note.Version, note.Title)
		for _, line := range note.Changes {
			fmt.Fprintf(&text, "  • %s\r\n", line)
		}
		text.WriteString("\r\n")
	}
	var dlg *walk.Dialog
	var closeButton *walk.PushButton
	window := Dialog{
		AssignTo: &dlg, Title: "KeeperLoader changelog", Size: Size{Width: 680, Height: 510}, MinSize: Size{Width: 430, Height: 310},
		CancelButton: &closeButton, Layout: VBox{Spacing: 8},
		Children: []Widget{
			TextEdit{Text: text.String(), ReadOnly: true, VScroll: true},
			PushButton{AssignTo: &closeButton, Text: "Close", OnClicked: func() { dlg.Cancel() }},
		},
	}
	if _, err := window.Run(owner); err != nil {
		walk.MsgBox(owner, "Changelog", err.Error(), walk.MsgBoxIconError)
	}
}
