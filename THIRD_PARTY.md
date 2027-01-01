# Third-party notices

## UnityDoorstop

KeeperLoader uses UnityDoorstop as an external native bootstrap.

- Project: https://github.com/NeighTools/UnityDoorstop
- License: GNU Lesser General Public License v2.1
- Distribution: the executable-free Graveyard Keeper runtime package contains the official unmodified x64 proxy; the optional Manager bundles both unmodified x64 and x86 proxies for matching game executables
- Integrity: release builds pin and verify the official UnityDoorstop 4.5.0 archive SHA-256 `7bb953e8d883c8bde76ced96f6d0e45660ad6e0151880d8ab5856bf4f532b147`
- Modifications: none

UnityDoorstop is a bootstrap utility and is not part of KeeperLoader's managed API or runtime implementation.

The compiled manager also includes the Go runtime, `golang.org/x/sys`, `github.com/lxn/walk`, `github.com/lxn/win`, `gopkg.in/Knetic/govaluate.v3`, and `github.com/nwaples/rardecode/v2` (v2.4.7, BSD-2-Clause). Their notices are reproduced in `THIRD_PARTY_LICENSES.txt`.

## Desktop

The embedded desktop uses Wails v2, go-webview2, golang.org/x/image and the dependencies listed in THIRD_PARTY_LICENSES.txt. The Microsoft Edge WebView2 Runtime is supplied by the user's system. Interface symbols are adapted from Lucide 0.545.0. The lantern logo and window banner were generated for the interface. No Nexus thumbnails or personal credentials are bundled.
