//go:build windows

package main

import (
	"archive/zip"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func publisherFixture(t *testing.T, files map[string]string) (string, map[string]string) {
	t.Helper()
	filename := filepath.Join(t.TempDir(), "mod.zip")
	f, e := os.Create(filename)
	if e != nil {
		t.Fatal(e)
	}
	w := zip.NewWriter(f)
	for name, b := range files {
		ent, e := w.Create(name)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = ent.Write([]byte(b)); e != nil {
			t.Fatal(e)
		}
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	root, paths, e := unpackMod(filename, t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	return root, paths
}
func sumLine(name, b string) string { return fmt.Sprintf("%x  %s\n", sha256.Sum256([]byte(b)), name) }
func TestPublisherChecksumPackage(t *testing.T) {
	for _, prefix := range []string{"", "Windows/Release/"} {
		dll := "BepInEx/plugins/Example/Example.dll"
		files := map[string]string{prefix + dll: "plugin", prefix + "LICENSE": "MIT", prefix + "START-HERE.txt": "instructions"}
		list := ""
		for key, b := range files {
			list += sumLine(strings.TrimPrefix(key, prefix), b)
		}
		files[prefix+"SHA256SUMS"] = "\ufeff" + strings.ReplaceAll(list, "\n", "\r\n")
		root, paths := publisherFixture(t, files)
		out, hashes, e := prepareExternalPayload(root, paths)
		if e != nil || len(hashes) != 4 {
			t.Fatal(e, hashes)
		}
		for key, b := range files {
			rel := "keeperloader-package-docs/" + key
			if key == prefix+dll {
				rel = "Example/Example.dll"
			}
			got, e := os.ReadFile(filepath.Join(out, rel))
			if e != nil || string(got) != b {
				t.Fatal(key, e)
			}
		}
	}
}
func TestPublisherVariedLayout(t *testing.T) {
	dll := "Manual Edition/BepInEx/plugins/Other/Mod with spaces.dll"
	files := map[string]string{dll: "plugin", "Manual Edition/BepInEx/plugins/Other/data/table.json": "{}",
		"Manual Edition/README.md": "inside", "README.md": "outside", "Manual Edition/LEEME.txt": "hello",
		"Manual Edition/docs/images/guide.png": "image", "Manual Edition/docs/de/Guide.md": "steps",
		"Manual Edition/manifest.json": "{}", "Manual Edition/icon.png": "png", "COPYING": "license",
		"ΟΔΗΓΙΕΣ ΕΓΚΑΤΑΣΤΑΣΗΣ.txt": "οδηγίες", "Manual Edition/CHANGELOG": "changes",
		"checksums.sha256": fmt.Sprintf("%X *%s\n", sha256.Sum256([]byte("plugin")), strings.ReplaceAll(dll, "/", "\\"))}
	root, paths := publisherFixture(t, files)
	out, hashes, e := prepareExternalPayload(root, paths)
	if e != nil || len(hashes) != len(files) {
		t.Fatal(e, hashes)
	}
	for key, want := range files {
		rel := "keeperloader-package-docs/" + key
		if name, ok := strings.CutPrefix(key, "Manual Edition/BepInEx/plugins/"); ok {
			rel = name
		}
		data, e := os.ReadFile(filepath.Join(out, rel))
		if e != nil || string(data) != want {
			t.Fatal(key, e)
		}
	}
}
func TestPublisherRejectsBadChecksums(t *testing.T) {
	dll := "BepInEx/plugins/p.dll"
	good := sumLine(dll, "ok")
	for name, list := range map[string]string{
		"empty": "", "bad-format": "not a hash", "mismatch": sumLine(dll, "edited"),
		"duplicate": good + strings.ToUpper(good), "missing": good + sumLine("missing", ""),
		"self": good + sumLine("sha256sums", ""), "parent": good + sumLine("../LICENSE", "license"),
		"absolute": good + sumLine("C:/tmp/file", ""), "omitted-dll": sumLine("LICENSE", "license"),
		"oversized": good + strings.Repeat("#comment\n", 120000),
	} {
		t.Run(name, func(t *testing.T) {
			root, paths := publisherFixture(t, map[string]string{dll: "ok", "LICENSE": "license", "sha256sums": list})
			if _, _, e := prepareExternalPayload(root, paths); e == nil || !strings.Contains(e.Error(), "SHA256SUMS") {
				t.Fatal(e)
			}
		})
	}
}
func TestPublisherDoesNotGrantExecutableAccess(t *testing.T) {
	dll := "BepInEx/plugins/p.dll"
	for _, extra := range []string{"install.ps1", "BepInEx/core/other.dll", "docs/payload.cmd", "docs/info.exe", "setup.bat", "config/readme.txt", "BepInEx/patchers/x.dll", "other.dll", "LICENSE.exe", "binary", "docs/trick.lnk", "winhttp.dll"} {
		bytes := "MZ\x00data"
		root, paths := publisherFixture(t, map[string]string{dll: "ok", extra: bytes, "sha256sums": sumLine(dll, "ok") + sumLine(extra, bytes)})
		if _, _, e := prepareExternalPayload(root, paths); e == nil {
			t.Fatal("unexpected file accepted", extra)
		}
	}
}
func TestKeeperAssistantListing(t *testing.T) {
	m := &InstalledMod{ID: "local.keeper.loader", Mode: bepMode, Name: "Keeper Assistant Loader"}
	if listing(m) != "219" {
		t.Fatal("missing Nexus listing")
	}
	m.Name = "Other"
	if listing(m) != "" {
		t.Fatal("unrelated package matched")
	}
}
func TestWrappedLooseChecksum(t *testing.T) {
	for _, content := range []string{"ok", "corrupt"} {
		root, paths := publisherFixture(t, map[string]string{"Release/plugin.dll": content, "Release/SHA256SUMS.txt": sumLine("plugin.dll", "ok")})
		_, _, e := prepareExternalPayload(root, paths)
		if (e == nil) != (content == "ok") {
			t.Fatal(content, e)
		}
	}
}
