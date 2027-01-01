package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/nwaples/rardecode/v2"
)

const modFileFilter = "Mod files (*.zip, *.rar, *.dll)|*.zip;*.rar;*.dll|Archives (*.zip, *.rar)|*.zip;*.rar|BepInEx plugin (*.dll)|*.dll"
const maxModBytes = 256 << 20

// Keep the ZIP path and collision checks authoritative for all three formats.
// Non-ZIP inputs use a bounded, uncompressed temporary ZIP in the private stage.
// No RAR path is ever passed to the OS or to a command-line extractor.
func unpackMod(input, stage string) (string, map[string]string, error) {
	archive := input
	kind := strings.ToLower(filepath.Ext(input))
	switch kind {
	case ".zip":
	case ".rar", ".dll":
		archive = filepath.Join(stage, "converted.zip")
		if err := convertMod(input, archive, kind); err != nil {
			return "", nil, err
		}
		defer os.Remove(archive)
	default:
		return "", nil, errors.New("select a ZIP, a single-volume RAR, or a standalone BepInEx 5 DLL")
	}
	root := filepath.Join(stage, "files")
	if err := os.Mkdir(root, 0700); err != nil {
		return "", nil, err
	}
	files, err := extractVerifiedArchive(archive, root)
	if err != nil {
		return "", nil, err
	}
	return normalizeModLayout(root, files)
}

func convertMod(input, output, kind string) (err error) {
	in, err := os.Open(input)
	if err != nil {
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxModBytes+(8<<20) {
		return errors.New("select a non-empty local mod file up to 264 MB")
	}
	out, err := os.OpenFile(output, os.O_EXCL|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer func() {
		if e := out.Close(); err == nil {
			err = e
		}
	}()
	zw := zip.NewWriter(out)
	defer func() {
		if e := zw.Close(); err == nil {
			err = e
		}
	}()
	if kind == ".dll" {
		if info.Size() > 32<<20 {
			return errors.New("standalone plugin exceeds 32 MB")
		}
		return storeModEntry(zw, filepath.Base(input), false, info.Size(), in)
	}
	// Reader mode never opens a sibling volume, even for a split archive.
	rr, err := rardecode.NewReader(in, rardecode.MaxDictionarySize(128<<20))
	if err != nil {
		return rarError(err)
	}
	remaining := int64(maxModBytes)
	for count := 0; ; count++ {
		h, e := rr.Next()
		if e == io.EOF {
			return nil
		}
		if e != nil {
			return rarError(e)
		}
		if count >= 2048 {
			return errors.New("RAR contains more than 2048 entries")
		}
		if h.Encrypted || h.HeaderEncrypted {
			return errors.New("password-protected RARs are unsupported. Choose an unencrypted download")
		}
		if h.LinkType != rardecode.LinkTypeNone || h.Mode()&os.ModeSymlink != 0 || (!h.IsDir && !h.Mode().IsRegular()) {
			return errors.New("RAR links and special files are unsupported")
		}
		if h.UnKnownSize || h.UnPackedSize < 0 || h.UnPackedSize > remaining || (h.IsDir && h.UnPackedSize != 0) {
			return errors.New("RAR size is invalid or exceeds 256 MB unpacked")
		}
		remaining -= h.UnPackedSize
		if e = storeModEntry(zw, h.Name, h.IsDir, h.UnPackedSize, rr); e != nil {
			return rarError(e)
		}
	}
}

func rarError(err error) error {
	return fmt.Errorf("cannot import RAR. Choose a complete, unencrypted, single-volume archive: %w", err)
}

func storeModEntry(zw *zip.Writer, name string, dir bool, size int64, r io.Reader) error {
	if len(name) > 4096 {
		return errors.New("archive path too long")
	}
	clean, err := normalizedArchivePath(name)
	if err != nil {
		return err
	}
	if dir {
		clean += "/"
	}
	w, err := zw.CreateHeader(&zip.FileHeader{Name: clean, Method: zip.Store})
	if err != nil || dir {
		return err
	}
	n, err := io.Copy(w, io.LimitReader(r, size+1))
	if err != nil {
		return err
	}
	if n != size {
		return errors.New("mod file size mismatch")
	}
	return nil
}

// Remove packaging folders only when they lead to a known package root.
// A loose plugin's own directory and its relative resource paths stay intact.
func normalizeModLayout(root string, files map[string]string) (string, map[string]string, error) {
	if len(files) == 0 {
		return "", nil, errors.New("the archive contains no files")
	}
	prefix := ""
	found := false
	hasDLL := false
	for key := range files {
		if strings.HasSuffix(key, ".dll") {
			hasDLL = true
		}
		parts := strings.Split(key, "/")
		for i, p := range parts {
			if p == "core" || p == "config" || p == "patchers" {
				break
			}
			if (p == "keepermod.json" && i == len(parts)-1) || (p == "bepinex" && i+2 < len(parts) && parts[i+1] == "plugins") {
				candidate := strings.Join(parts[:i], "/")
				if candidate != "" {
					candidate += "/"
				}
				if found && prefix != candidate {
					return "", nil, errors.New("multiple mod roots detected. Choose one mod package at a time")
				}
				prefix, found = candidate, true
			}
		}
	}
	// Only native packages need the wrapper stripped here. External packages
	// retain archive-relative paths for publisher checksums and nested docs.
	if _, native := files[prefix+"keepermod.json"]; !native && hasDLL {
		return root, files, nil
	}
	if prefix != "" {
		stripped := map[string]string{}
		nested := ""
		for key, path := range files {
			sub, inside := strings.CutPrefix(key, prefix)
			if !inside && !isNativeWrapperDocument(key) {
				return "", nil, fmt.Errorf("file outside the mod folder: %s", key)
			}
			if _, dup := stripped[sub]; dup {
				return "", nil, fmt.Errorf("duplicate mod file: %s", sub)
			}
			stripped[sub] = path
			if inside && nested == "" {
				nested = path
				for range strings.Split(sub, "/") {
					nested = filepath.Dir(nested)
				}
			}
		}
		root, files = nested, stripped
	}
	if _, native := files["keepermod.json"]; !native && !hasDLL {
		return "", nil, errors.New("no plugin DLL or keepermod.json found. Select the main mod download")
	}
	return root, files, nil
}

type pluginApproval func(plugin pluginMetadata, previous *InstalledMod, activate bool) bool

var errImportCancelled = errors.New("installation cancelled")

func importMod(game *GameInfo, path string, current *InstalledMod, confirm pluginApproval) (*InstalledMod, string, error) {
	if err := assertGameStopped(game); err != nil {
		return nil, "", err
	}
	if current != nil && (!modIDPattern.MatchString(current.ID) || current.Mode == legacyExternalPluginMode) {
		return nil, "", errors.New("select an active mod format to update")
	}
	version, err := validateGameRecord(game)
	if err != nil {
		return nil, "", err
	}
	stage, err := os.MkdirTemp(filepath.Join(game.GameDirectory, "KeeperLoader"), ".import-")
	if err != nil {
		return nil, "", err
	}
	defer os.RemoveAll(stage)
	root, files, err := unpackMod(path, stage)
	if err != nil {
		return nil, "", err
	}
	_, native := files["keepermod.json"]
	external := !native
	if current != nil && (current.Mode == bepMode) != external {
		return nil, "", errors.New("the selected mod and update use different loaders")
	}
	if external {
		return installBepPayload(game, root, files, current, confirm)
	}
	options := modInstallOptions{}
	if current != nil {
		options = modInstallOptions{ExpectedID: current.ID, CurrentVersion: current.Version, RequireNewer: true}
	}
	return installNativePayload(game, root, files, version, options)
}
