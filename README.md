# KeeperLoader for Graveyard Keeper

[Download 0.9.4 Preview on Nexus Mods](https://www.nexusmods.com/graveyardkeeper/mods/168?tab=files) · [Installation and screenshots](docs/0.9.4/README.md) · [Changelog](CHANGELOG.md) · [Mod development](DEVELOPING_MODS.md)

KeeperLoader is a Windows mod manager for the original **Graveyard Keeper** on Steam. The 0.9.4 preview brings native KeeperLoader mods and compatible BepInEx 5 plugins into one searchable library. Switch between list and grid views, manage individual mods and roll back to earlier versions.

![KeeperLoader 0.9.4 with three native mods by tonakis2108](docs/0.9.4/screenshots/KeeperLoader-094-Grid.png)

## Get started with 0.9.4

1. Close the game and manager. Use **Manual download** on Nexus Mods. Extract the **manager ZIP** into a fresh folder outside the game, keeping `runtime` next to `KeeperLoader-Manager.exe`.
2. Run the manager, check the game location in **Settings** and choose **Install KeeperLoader** if needed.
3. Leave the **mod ZIP** intact. Drop it onto the window or choose **Mods → Install Mod**. Check the detected name and version before confirming.
4. Enable the mod and choose **Launch Game** or start Graveyard Keeper through Steam.

The preview supports x86 and x64 Unity Mono game builds on 64-bit Windows. See the [upgrade and troubleshooting guide](docs/0.9.4/README.md) and [optional BepInEx setup](docs/0.9.4/COMPATIBILITY.md). Native Windows restart and in-game validation are still pending. Keep separate backups of your saves.

## Mods shown in the screenshots

These three native mods by tonakis2108 are available separately.

- [Crop Growth Speed](https://www.nexusmods.com/graveyardkeeper/mods/179) adjusts crop growth from 1× to 100×.
- [Minimap](https://www.nexusmods.com/graveyardkeeper/mods/169) follows your position and shows optional resource markers.
- [Stackable Heavies](https://www.nexusmods.com/graveyardkeeper/mods/170) lets you carry stacks of matching logs, stone, marble or ore.

## Source and builds

The Windows manager uses Go 1.26.12 and Wails. See the [Windows build workflow](.github/workflows/build.yml) for the runtime, compatibility layer, tests, resource generation and packaging steps. Start with **go test ./...** and **go vet ./...** on Windows. The source tree includes the local thumbnail implementation for the Nexus edition. The release download is the original Nexus package. A rebuild from this tree can produce a different binary.

[Release history](changelog.json) · [Compatibility notes](COMPATIBILITY.md) · [Earlier GitHub releases](https://github.com/tonakis2108/KeeperModLoader/releases)

## Mod development and licensing

See the [developer guide](DEVELOPING_MODS.md) for the native API and package format. [Report an issue](https://github.com/tonakis2108/KeeperModLoader/issues) with your manager version, mod version and steps to reproduce it. Remove personal paths and account details from logs before posting.

KeeperLoader is licensed under [LGPL-2.1-or-later](LICENSE). See the [third-party notices](THIRD_PARTY.md) and [license texts](THIRD_PARTY_LICENSES.txt) for this source version. The Nexus ZIP includes notices for its bundled components.
