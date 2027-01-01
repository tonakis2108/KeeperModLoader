# Optional BepInEx 5 compatibility (0.9.4 preview)

This is an opt-in feature for the Windows x86 or x64 Unity Mono Steam version of
Graveyard Keeper. Other games, BepInEx 6, IL2CPP and preloader patchers are
not supported. Existing native KeeperLoader API source and mod packages are
unchanged. Compatibility still requires an in-game regression test before
a stable release can be claimed.

## Use

1. Close the game and the old manager. Extract the complete manager ZIP to a new folder.
2. Run KeeperLoader-Manager.exe. Select Graveyard Keeper. For a first install, choose **Install KeeperLoader**. An existing v0.8.0, v0.8.1, v0.9.0, v0.9.1, v0.9.2 or v0.9.3 installation can import mods directly.
3. Open **Mods → Install Mod**. Select the original ZIP or single-volume RAR from Nexus, or a standalone DLL if the plugin needs no companion files. Keep multi-file mods in their archive.
4. Check the detected plugin name, version and publisher's game target. Accept only trusted code. On first use, the confirmation also enables bundled BepInEx 5.4.23.5. No separate BepInEx, WinRAR or 7-Zip install is needed.
5. Launch through Steam. Check KeeperLoader/logs/latest.log and BepInEx/LogOutput.log if the plugin does not appear.

Native KeeperLoader packages use the same file picker. An existing BepInEx plugin with the same ID is offered as an update if its version increases. **Update from file** also accepts ZIP, RAR and standalone BepInEx DLLs.

The unified mod list labels
each type. Enable/disable, update and restore operate on separate directories.
External disable moves its entire package outside the BepInEx plugin search
directory. Configuration remains under BepInEx/config. External uninstall is
recoverable: it archives the package and preserves configuration/backups.
Loaded status is NOT inferred from installed/enabled status. BepInEx can skip
plugins or report startup failures; inspect the current launch's log.

Settings → Native mode disables compatibility without deleting its files or
configuration. Safe mode next launch bypasses BepInEx entirely and starts the
native host with native mods paused. To update the game-local runtime, restore
native mode, choose Settings → Update runtime, then enable BepInEx again.
The same Enable / repair action refreshes only the owned official core, native
host, licences and notices from the verified bundled payload. Documentation
changes and rebuilt host DLLs no longer require uninstalling compatibility.
Installed plugins, disabled status, configuration and native mods are preserved.
Unknown runtime DLLs, unregistered plugins and patchers are still rejected.
Refresh is staged and rolls back if replacing a component fails.
To remove compatibility, uninstall managed external plugins first; the owned
BepInEx directory is archived in the game folder, not permanently deleted.

## Boundaries

- RAR support is built into the manager. Use an unencrypted, single-volume archive with at most 2,048 entries, 256 MiB unpacked and a dictionary up to 128 MiB. Encrypted archives, split sets and links are unsupported.
- Install required dependencies first. Use a single plugin package for Windows x86 or x64 Unity Mono. QModManager packages and BepInEx core distributions are unsupported.

- DLLs are read with Mono.Cecil by a precompiled, bounded metadata inspector.
  No DLL code, attribute constructors or plugin lifecycle methods run during
  installation. There is no player-side compiler or runtime downloader.
- One existing Doorstop bootstrap dispatches to the official preloader before
  game assemblies load. The official chainloader starts the Native Host adapter.
- Each external package must contain exactly one concrete BepInEx 5 plugin.
  Other DLLs must be managed private dependencies with unique assembly names.
- ZIP and RAR downloads can contain loose plugin files or a single BepInEx/plugins directory under a wrapper. The manager preserves plugin resource paths.
- Alongside a BepInEx/plugins tree, the importer recognizes text and Markdown guides, short extensionless text such as COPYING, common raster images and manifest.json, metadata.json or modinfo.json. Documentation folders can contain localized subfolders. These files are retained under keeperloader-package-docs inside the managed package. File names need not be in English.
- An optional SHA256SUMS, SHA256SUMS.txt, SHA256SUM, SHA256SUM.txt or checksums.sha256 file at the package or wrapper root is verified before installation. Use one list up to 1 MiB. Each row gives the SHA-256 digest, two spaces or a space and an asterisk, then a path relative to the list. Every DLL must be covered. Matching hashes detect corruption but do not establish publisher identity.
- Runtime replacements, core and patcher files, game assemblies, shared Harmony or MonoMod assemblies, setup scripts, nested archives and mixed native/external packages are rejected. Keep multi-file mods intact. Only install code you trust.
- Process filters, GUIDs, versions, hard dependencies, incompatibilities,
  duplicate assemblies and dependency cycles are checked. The official
  chainloader additionally enforces its own loading rules.
- Absence of a process filter does not establish game compatibility. The user
  must confirm the publisher's target. Mods from GK1 cannot be assumed to run
  in GK2 or other games.
- Existing unowned BepInEx installations are not adopted, overwritten or removed.
- Plugins run in-process with the game's privileges. They are NOT sandboxed.
  Metadata checks/hashes do not establish that arbitrary mod code is safe and
  cannot rule out gameplay patch conflicts or prevent a plugin crashing the game.
- Only plugin-declared dependencies are checked ahead of time; arbitrary
  assembly references and patch compatibility still require runtime testing.
- No zero-detection VirusTotal result is promised.

## Upstream identity and licences

Unmodified official release: BepInEx 5.4.23.5 (MIT, copyright 2018 Bepis).
Release/source: https://github.com/BepInEx/BepInEx/releases/tag/v5.4.23.5
Pinned Windows x64 ZIP SHA-256:
82f9878551030f54657792c0740d9d51a09500eeae1fba21106b0c441e6732c4

Some builds retain the original ZIP under upstream/. The Nexus package contains the extracted runtime only. The release-tag licence, NOT
the different licence on the current BepInEx 6 development branch, applies.

Required upstream libraries: HarmonyX 2.9.0 (MIT), MonoMod 22.1.29.1 (MIT),
Mono.Cecil 0.10.4 (MIT), UnityDoorstop 4.5.0 (LGPL-2.1, existing distribution
notices). Licence texts are retained under licenses/ in the compatibility
payload. Source links:
https://github.com/BepInEx/HarmonyX/tree/v2.9.0
https://github.com/MonoMod/MonoMod/tree/v22.01.29.01
https://github.com/jbevain/cecil/tree/0.10.4
https://github.com/NeighTools/UnityDoorstop/tree/v4.5.0

KeeperLoader and its new adapter/inspector remain under the repository's
LGPL-2.1-or-later licence. No upstream BepInEx source is copied or modified.
