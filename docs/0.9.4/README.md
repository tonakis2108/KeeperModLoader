# KeeperLoader 0.9.4 Preview

[Download the Windows x64 manager on Nexus Mods](https://www.nexusmods.com/graveyardkeeper/mods/168?tab=files) · [Release notes](../../CHANGELOG.md) · [BepInEx compatibility](COMPATIBILITY.md)

KeeperLoader manages native mods and compatible BepInEx 5 plugins for the original **Graveyard Keeper** on Steam. Browse your library, switch mods on or off, restore an earlier version and launch the game from one window.

![Grid view showing Crop Growth Speed, KeeperLoader Minimap and Stackable Heavies](screenshots/KeeperLoader-094-Grid.png)

## Install or upgrade

Use 64-bit Windows with the x86 or x64 Unity Mono build of the game. The modern interface uses Microsoft Edge WebView2. A classic interface is included. This is a preview. Native Windows restart and in-game validation are still pending. Back up your game saves separately.

1. Close the game and any running copy of KeeperLoader.
2. Select **Manual download** for **KeeperLoader 0.9.4 Preview - Windows x64**. Extract the entire manager ZIP into a new permanent folder outside the game. Keep `runtime` beside `KeeperLoader-Manager.exe`.
3. Run `KeeperLoader-Manager.exe`. Check the Steam game location in **Settings** and choose **Browse** if necessary.
4. On first setup, choose **Install KeeperLoader**. If the manager detects an existing loader, you can keep your installed mods.

**Upgrading from 0.8.0 or any version through 0.9.2?** Use the fresh folder above. Keep the old folder until the new manager starts. From 0.9.3 you can also use **Settings → Update from ZIP** with the complete manager archive. **Update runtime** updates the game installation separately.

## Try a native mod

The example library uses three mods by [tonakis2108](https://github.com/tonakis2108). Download each mod separately.

| Mod | What to try |
| --- | --- |
| [Crop Growth Speed](https://www.nexusmods.com/graveyardkeeper/mods/179) | Visit a growing crop, select 25× and look for **Working** in the panel. |
| [Minimap](https://www.nexusmods.com/graveyardkeeper/mods/169) | Load a save, close the menus and drag the map to a new position. |
| [Stackable Heavies](https://www.nexusmods.com/graveyardkeeper/mods/170) | Carry a log, approach another log and press **E** to stack them. |

1. Close the game. Choose **Manual download** on the mod’s Files tab and leave the mod ZIP intact.
2. Choose **Mods → Install Mod** or drop the ZIP onto the manager. Review the detected name and version before confirming. Install required dependencies first.
3. Enable the mod and select **Launch Game** or start the game through Steam. The switch shows what is scheduled to load. Check the game log to confirm what loaded.
4. To update, select the mod and choose **Update from file**. To roll back, open **Backups** and select an available version. Mod backups exclude game saves.

## Compatible plugins

The manager also accepts single-volume RAR archives and standalone BepInEx 5 DLLs. Keep plugins with supporting files together in their original archive. Only install code you trust. Plugins run with the game’s permissions.

KeeperLoader can enable the included BepInEx 5.4.23.5 runtime. If you already manage BepInEx independently, read the [compatibility guide](COMPATIBILITY.md) before switching. Avoid installing a second distribution over the managed runtime. Split or encrypted RARs, BepInEx 6, IL2CPP, QModManager and Graveyard Keeper 2 are unsupported.

## Screenshots

These examples use locally selected thumbnails. The Nexus edition makes no automatic thumbnail requests.

| [Mod details](screenshots/KeeperLoader-094-Details.png) | [Loader filter](screenshots/KeeperLoader-094-Minimap.png) |
| --- | --- |
| ![Crop Growth Speed version and controls](screenshots/KeeperLoader-094-Details.png) | ![Minimap selected in the native library](screenshots/KeeperLoader-094-Minimap.png) |
| [Search and thumbnails](screenshots/KeeperLoader-094-Search.png) | [Backups](screenshots/KeeperLoader-094-Backups.png) |
| ![Stackable Heavies search result](screenshots/KeeperLoader-094-Search.png) | ![Restorable mod versions](screenshots/KeeperLoader-094-Backups.png) |
| [Settings](screenshots/KeeperLoader-094-05-Settings.png) | [Changelog](screenshots/KeeperLoader-094-06-Changelog.png) |
| ![Runtime settings and safe mode](screenshots/KeeperLoader-094-05-Settings.png) | ![Offline release history](screenshots/KeeperLoader-094-06-Changelog.png) |

## Troubleshooting

- **Mods do not load.** Open **Activity** and compare the game and startup DLL architectures. If KeeperLoader detects a known mismatch, review the **Repair startup** option. It backs up the recognized proxy before replacing it.
- **The game fails to start.** Try **Settings → Skip mods once** to isolate a mod conflict. Check the game folder, enabled mods and dependencies before retrying.
- **An update did not reopen the manager.** Use the fresh-folder steps above. Check the running version, executable path and last update result in **Settings**.
- **Reporting a problem.** Include the manager version, mod link, archive name, exact error and relevant lines from `KeeperLoader/logs/latest.log` or `BepInEx/LogOutput.log`. Remove personal paths and account details before [opening an issue](https://github.com/tonakis2108/KeeperModLoader/issues).

## Package verification

The original Nexus archive is `KeeperLoader-Manager-Windows-x64-v0.9.4-Nexus.zip` (8,776,478 bytes). Nexus may rename the downloaded file. Its SHA-256 is

```text
4285fc8d46aa4dcf61bf6f304fac5860a23980af1be7c231717e24d1febaa55b
```

Use PowerShell’s `Get-FileHash` on the downloaded ZIP to compare. The extracted package includes its own file checksums and component notices. The Windows application is unsigned. Keep Windows security protections enabled.

KeeperLoader is licensed under [LGPL-2.1-or-later](../../LICENSE). Thanks to the BepInEx and UnityDoorstop contributors. The lantern and banner artwork are AI-generated. Development and documentation used AI assistance.
