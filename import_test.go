//go:build windows

package main

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

// RAR5 solid archive of two small text placeholders in Nested/BepInEx/plugins/Example.
// This tests extraction and layout only. Neither file contains executable code.
const importRARFixture = "UmFyIRoHAQAJ78hvCwEFBwQGAQGAgIAAR3CARkgCAwuhAASVAKSDAk5trbKAGwEqTmVzdGVkL0JlcEluRXgvcGx1Z2lucy9FeGFtcGxlL0V4YW1wbGUuZGxsCgMTXGo1a8O2BwXDhx4wBCL6Qv5CiauETORe24S/3+M9DcXMyugVr+I36EBvnIobSAIDC4gABIkApIMCNiK/xsAbASpOZXN0ZWQvQmVwSW5FeC9wbHVnaW5zL0V4YW1wbGUvRXhhbXBsZS50eHQKAxNcajVrw7YHBUAfBS9CyzoApi4tmjYCAwsAAQDtgwHAAAEeTmVzdGVkL0JlcEluRXgvcGx1Z2lucy9FeGFtcGxlCgMTXGo1a8O2BwXY9d43LgIDCwABAO2DAcAAARZOZXN0ZWQvQmVwSW5FeC9wbHVnaW5zCgMTXGo1a8O2BwXp0RC3JgIDCwABAO2DAcAAAQ5OZXN0ZWQvQmVwSW5FeAoDE1xqNWvDtgcFiCJqKx4CAwsAAQDtgwHAAAEGTmVzdGVkCgMTXGo1a8O2BwUdd1ZRAwUEAA=="

func TestImportRARWithWrapperAndResources(t *testing.T) {
	data, err := base64.StdEncoding.DecodeString(importRARFixture)
	if err != nil {
		t.Fatal(err)
	}
	input := filepath.Join(t.TempDir(), "mod.RAR")
	if err = os.WriteFile(input, data, 0600); err != nil {
		t.Fatal(err)
	}
	stage := t.TempDir()
	root, files, err := unpackMod(input, stage)
	if err != nil {
		t.Fatal(err)
	}
	payload, hashes, err := prepareExternalPayload(root, files)
	if err != nil || len(hashes) != 2 {
		t.Fatalf("payload: %v, %v", hashes, err)
	}
	for file, want := range map[string]string{"Example.dll": "mock dll for staging\n", "Example.txt": "resource\n"} {
		got, e := os.ReadFile(filepath.Join(payload, "Example", file))
		if e != nil || string(got) != want {
			t.Fatalf("resource %s: %q, %v", file, got, e)
		}
	}
	if fileExists(filepath.Join(stage, "converted.zip")) {
		t.Fatal("temporary ZIP was retained")
	}
	if err = os.WriteFile(input, data[:45], 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err = unpackMod(input, t.TempDir()); err == nil {
		t.Fatal("truncated RAR accepted")
	}
}

func TestImportLooseDLLAndNestedZip(t *testing.T) {
	dll := filepath.Join(t.TempDir(), "MyPlugin.DLL")
	if err := os.WriteFile(dll, []byte("plugin"), 0600); err != nil {
		t.Fatal(err)
	}
	_, files, err := unpackMod(dll, t.TempDir())
	if err != nil || len(files) != 1 || files["myplugin.dll"] == "" {
		t.Fatalf("standalone DLL: %v, %v", files, err)
	}
	for _, names := range [][]string{
		{"Outer/Inner/BepInEx/plugins/Mod/Mod.dll", "README.txt"},
		{"Mod/Plugin.dll", "Mod/assets/icon.png"},
		{"BepInEx/plugins/Mod.dll", "LICENSE"},
	} {
		path := writeArchiveLayoutFixture(t, names)
		dir, m, e := unpackMod(path, t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		_, checks, e := prepareExternalPayload(dir, m)
		if e != nil || len(checks) != 2 {
			t.Fatalf("lost files %v: %v", names, e)
		}
	}
}

func TestImportRejectsAmbiguousAndUnsafePackages(t *testing.T) {
	for _, names := range [][]string{
		{"Mod/BepInEx/plugins/Mod.dll", "other.dll"},
		{"Mod/BepInEx/plugins/Mod.dll", "Mod/BepInEx/core/Runtime.dll"},
		{"Mod/BepInEx/plugins/Mod.dll", "Mod/BepInEx/config/mod.cfg"},
		{"One/BepInEx/plugins/A.dll", "Two/BepInEx/plugins/B.dll"},
		{"A.dll", "../escape.txt"},
		{"Plugin.dll", "Library.rar"},
		{"Plugin.dll", "other.7z"},
		{"Plugin.dll", "setup.exe"},
		{"README.md"},
	} {
		path := writeArchiveLayoutFixture(t, names)
		dir, m, e := unpackMod(path, t.TempDir())
		if e == nil {
			_, _, e = prepareExternalPayload(dir, m)
		}
		if e == nil {
			t.Fatalf("unexpected acceptance: %v", names)
		}
	}
}
