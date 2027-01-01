//go:build windows

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMinimapIdentity(t *testing.T) {
	for _, c := range []struct{ id, loader, want string }{
		{"quan2808.gyk.minimap", bepMode, "201"},
		{"keeperloader.minimap", "native", "169"},
		{"quan2808.gyk.minimap", "native", ""},
		{"other.minimap", bepMode, ""},
		{"keepermodloader.crop-growth-speed", "native", "179"},
	} {
		if listing(&InstalledMod{Name: "Minimap", ID: c.id, Mode: c.loader}) != c.want {
			t.Fatal(c)
		}
	}
}
func TestProxySelectionRejectsInvalidFiles(t *testing.T) {
	base := t.TempDir()
	if proxyHash("arm64") != "" {
		t.Fatal("arm accepted")
	}
	for _, a := range []string{"x86", "x64"} {
		if _, e := matchingProxy(base, a); e == nil {
			t.Fatal("missing proxy accepted")
		}
	}
	if e := os.WriteFile(filepath.Join(base, "winhttp.dll"), []byte("unknown"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := matchingProxy(base, "x64"); e == nil {
		t.Fatal("invalid DLL accepted")
	}
}
func TestPackagedProxyRepair(t *testing.T) {
	if os.Getenv("TEST_ROOT") == "" {
		t.Skip("requires staged distribution beside test binary")
	}
	payload, e := runtimePayloadRoot()
	if e != nil {
		t.Fatal(e)
	}
	for _, a := range []string{"x86", "x64"} {
		t.Run(a, func(t *testing.T) {
			g := pluginTestGame(t)
			g.Architecture = a
			proxy, e := matchingProxy(payload, a)
			if e != nil {
				t.Fatal(e)
			}
			g.ExecutablePath = filepath.Join(g.GameDirectory, g.ExecutableName)
			// Use a file with the real PE machine type as an inert executable fixture.
			if e = copyFile(proxy, g.ExecutablePath); e != nil {
				t.Fatal(e)
			}
			if _, e = enableLoader(g); e != nil {
				t.Fatal(e)
			}
			if executableArchitecture(installedProxy(g)) != a {
				t.Fatal("wrong DLL on fresh install")
			}
			if _, e = enableCompatibility(g); e != nil {
				t.Fatal(e)
			}
			if _, e = repairStartup(g, payload); e == nil {
				t.Fatal("changed matching DLL")
			}
			other := "x86"
			if a == "x86" {
				other = "x64"
			}
			wrong, e := matchingProxy(payload, other)
			if e != nil {
				t.Fatal(e)
			}
			if e = copyFile(wrong, installedProxy(g)); e != nil {
				t.Fatal(e)
			}
			st := library([]*GameInfo{g}, 0)
			if !st.Repairable || !st.Compat || !strings.Contains(st.Warning, other) {
				t.Fatal(st)
			}
			f, e := os.OpenFile(installedProxy(g), os.O_APPEND|os.O_WRONLY, 0600)
			if e != nil {
				t.Fatal(e)
			}
			f.Write([]byte("changed"))
			f.Close()
			if _, e = repairStartup(g, payload); e == nil {
				t.Fatal("modified DLL overwritten")
			}
			if e = copyFile(wrong, installedProxy(g)); e != nil {
				t.Fatal(e)
			}
			settings := filepath.Join(g.GameDirectory, "BepInEx", "config", "quan2808.gyk.minimap.cfg")
			if e = writeAtomic(settings, []byte("Visible = true"), 0644); e != nil {
				t.Fatal(e)
			}
			if _, e = repairStartup(g, payload); e != nil {
				t.Fatal(e)
			}
			if data, _ := os.ReadFile(settings); string(data) != "Visible = true" || !compatibilityEnabled(g) {
				t.Fatal("config or marker changed")
			}
			if executableArchitecture(installedProxy(g)) != a || knownMismatch(g) {
				t.Fatal("failed repair")
			}
			backups, _ := filepath.Glob(filepath.Join(g.GameDirectory, "KeeperLoader", "backup", "startup-*", "winhttp.dll"))
			if len(backups) != 1 {
				t.Fatal("backup missing")
			}
			if dg, _ := fileSHA256(backups[0]); dg != proxyHash(other) {
				t.Fatal("backup changed")
			}
		})
	}
}
