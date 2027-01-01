package main

import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// Native packages still follow the original manifest rules.
func isNativeWrapperDocument(name string) bool {
	switch strings.ToLower(name) {
	case "readme", "readme.txt", "readme.md", "license", "license.txt", "license.md", "licence", "licence.txt", "licence.md", "changelog.txt", "changelog.md", "credits.txt", "authors.txt":
		return true
	}
	return false
}

func checksumFile(base string) bool {
	switch base {
	case "sha256sums", "sha256sums.txt", "sha256sum", "sha256sum.txt", "checksums.sha256":
		return true
	}
	return false
}

// Permit passive companion files at the archive root, wrapper boundaries or
// in documentation folders. Never treat a runtime/config tree as a wrapper.
func publisherFile(key, source, prefix string) bool {
	// Strip shared enclosing directories for classification only. The copy
	// underneath keeperloader-package-docs preserves every original component.
	base := path.Base(key)
	parts := strings.Split(key, "/")
	shared := strings.Split(prefix, "/")
	for i, dir := range parts[:len(parts)-1] {
		if i < len(shared)-1 && dir == shared[i] {
			continue
		}
		switch dir {
		case "docs", "doc", "documentation", "manual", "licenses", "licences", "screenshots", "images", "guides":
			// Localized subdirectories are fine. Reserved components are checked
			// independently on the final destination of every file.
		default:
			return false
		}
		break
	}
	if checksumFile(base) {
		return true
	}
	switch path.Ext(base) {
	case ".txt", ".md", ".markdown", ".rst", ".nfo", ".png", ".jpg", ".jpeg", ".webp":
		return true
	case ".json":
		return base == "manifest.json" || base == "metadata.json" || base == "modinfo.json"
	case "":
		// A short extensionless text file may be named COPYING, LICENSE, AUTHORS,
		// or localized by the publisher. Do not copy arbitrary binaries as text.
		stat, err := os.Stat(source)
		if err != nil || stat.Size() > 1<<20 {
			return false
		}
		b, err := os.ReadFile(source)
		return err == nil && utf8.Valid(b) && !strings.ContainsRune(string(b), 0) && !strings.HasPrefix(string(b), "MZ")
	}
	return false
}

// Infer one deployment root. All DLLs and resources underneath it move
// together. Extra directories outside it never get deployed as code.
func externalLayout(root string, files map[string]string) (prefix, payload string, err error) {
	payload = root
	for key, file := range files {
		parts := strings.Split(key, "/")
		for i := 0; i+2 < len(parts); i++ {
			if parts[i] != "bepinex" || parts[i+1] != "plugins" {
				continue
			}
			for _, parent := range parts[:i] {
				switch parent {
				case "core", "config", "patchers", "bepinex", "keeperloader-package-docs":
					return "", "", errors.New("reserved parent of BepInEx/plugins")
				}
			}
			candidate := strings.Join(parts[:i+2], "/") + "/"
			dir := file
			for range parts[i+2:] {
				dir = filepath.Dir(dir)
			}
			if prefix != "" && (candidate != prefix || payload != dir) {
				return "", "", errors.New("conflicting BepInEx plugin directories")
			}
			prefix, payload = candidate, dir
		}
	}
	return prefix, payload, nil
}
