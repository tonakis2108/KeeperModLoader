# KeeperLoader release notes

## 0.9.4 Preview · 31 December 2026

[Nexus download](https://www.nexusmods.com/graveyardkeeper/mods/168?tab=files) · [Setup and screenshots](docs/0.9.4/README.md)

**Settings → Changelog** now shows 21 versions of release notes offline. After a detected upgrade, the manager opens the notes once. You can reopen them from Settings or the classic interface. The Nexus edition uses local thumbnails and makes no automatic requests for artwork.

### Changes since 0.8.0

- Switch between list and grid views. Search, sort, filter by loader or status, and manage each mod from its details panel.
- Drop one ZIP, single-volume RAR or standalone BepInEx DLL onto the manager. Review the detected package before installing.
- Import more original archives containing author documentation, images and checksum files.
- Inspect startup diagnostics for x86 and x64 games and repair recognized startup DLL mismatches. The manager updater checks for a successful restart and attempts recovery on early exit.
- Choose a local PNG, JPEG or WebP up to 4 MiB under **Mod details → Thumbnail**.
- Open the creator’s optional Ko-fi and Buy Me a Coffee links from the sidebar.

For older managers through 0.9.2, extract the full manager ZIP into a fresh folder outside the game. Version 0.9.3 also supports **Settings → Update from ZIP**. Native Windows restart and in-game validation remain pending.

See [earlier GitHub releases](https://github.com/tonakis2108/KeeperModLoader/releases) for previous downloads and notes.
