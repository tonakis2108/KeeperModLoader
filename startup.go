package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Both DLLs come from the same pinned upstream UnityDoorstop 4.5.0 archive.
// A checksum list from the installation itself cannot authorize replacements.
func proxyHash(arch string) string {
	switch arch {
	case "x86":
		return "cc643b54484f694a8e0e6641cac79d74141009afc9e24d826f6fd7fd48fd182a"
	case "x64":
		return "8c6cdbc38836dee87e3368f5de1994d7c0ccebf29e4ce7aba3c0981f9375412c"
	}
	return ""
}
func matchingProxy(payload, arch string) (string, error) {
	dir := payload
	if arch == "x86" {
		dir = filepath.Join(dir, "proxies", "x86")
	}
	src := filepath.Join(dir, "winhttp.dll")
	digest, err := fileSHA256(src)
	if err != nil || proxyHash(arch) == "" || digest != proxyHash(arch) || executableArchitecture(src) != arch {
		return "", errors.New("matching startup DLL missing or invalid. Extract the full preview ZIP to a new folder")
	}
	return src, nil
}
func installedProxy(g *GameInfo) string { return filepath.Join(g.GameDirectory, "winhttp.dll") }
func knownMismatch(g *GameInfo) bool {
	path := installedProxy(g)
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 || !loaderEnabled(g) || !g.Supported || g.GameID != graveyardKeeperGameID || g.Backend != "Mono" || proxyHash(g.Architecture) == "" {
		return false
	}
	if !strings.EqualFold(filepath.Clean(g.ExecutablePath), filepath.Join(g.GameDirectory, "Graveyard Keeper.exe")) || executableArchitecture(g.ExecutablePath) != g.Architecture {
		return false
	}
	old := executableArchitecture(path)
	if old == g.Architecture || proxyHash(old) == "" {
		return false
	}
	digest, e := fileSHA256(path)
	return e == nil && digest == proxyHash(old)
}
func installProxy(src, dst, arch string) error {
	f, e := os.CreateTemp(filepath.Dir(dst), ".kl-proxy-*")
	if e != nil {
		return e
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if e = f.Close(); e != nil {
		return e
	}
	if e = copyFile(src, tmp); e != nil {
		return e
	}
	h, e := fileSHA256(tmp)
	if e != nil || proxyHash(arch) == "" || h != proxyHash(arch) || executableArchitecture(tmp) != arch {
		return errors.New("startup DLL verification failed")
	}
	return os.Rename(tmp, dst)
}
func repairStartup(g *GameInfo, payload string) (string, error) {
	if e := assertGameStopped(g); e != nil {
		return "", e
	}
	if !knownMismatch(g) {
		return "", errors.New("no verified KeeperLoader startup mismatch. No files changed")
	}
	src, e := matchingProxy(payload, g.Architecture)
	if e != nil {
		return "", e
	}
	backupRoot := filepath.Join(g.GameDirectory, "KeeperLoader", "backup")
	if e = os.MkdirAll(backupRoot, 0755); e != nil {
		return "", e
	}
	backup, e := os.MkdirTemp(backupRoot, "startup-"+timestamp()+"-")
	if e != nil {
		return "", e
	}
	dst := installedProxy(g)
	old := executableArchitecture(dst)
	saved := filepath.Join(backup, "winhttp.dll")
	if e = copyFile(dst, saved); e != nil {
		return "", e
	}
	digest, e := fileSHA256(saved)
	if e != nil || digest != proxyHash(old) || !knownMismatch(g) {
		return "", errors.New("startup files changed. Rescan the game before retrying")
	}
	if e = assertGameStopped(g); e != nil {
		return "", e
	}
	if e = installProxy(src, dst, g.Architecture); e != nil {
		return "", e
	}
	return fmt.Sprintf("Installed the %s startup DLL. Previous file backed up in %s. Launch the game and load a save.", g.Architecture, backup), nil
}
func startupStatus(g *GameInfo, st *LibraryState) {
	if proxyHash(g.Architecture) == "" {
		st.Warning = "Unsupported game architecture. Choose an x86 or x64 Mono installation."
		return
	}
	if !st.Ready {
		return
	}
	st.Proxy = executableArchitecture(installedProxy(g))
	if st.Proxy != g.Architecture {
		st.Repairable = knownMismatch(g)
		st.Warning = "Game " + g.Architecture + " · winhttp.dll " + st.Proxy + ". The startup DLL does not match the game."
		if !st.Repairable {
			st.Warning += " This file could not be verified for automatic repair."
		}
	}
	logTime := func(parts ...string) string {
		f, e := os.Stat(filepath.Join(g.GameDirectory, filepath.Join(parts...)))
		if e != nil {
			return "no log found"
		}
		return f.ModTime().Local().Format(time.DateTime)
	}
	st.LogTime = logTime("KeeperLoader", "logs", "latest.log")
	st.BepLogTime = logTime("BepInEx", "LogOutput.log")
}
