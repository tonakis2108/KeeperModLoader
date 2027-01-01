//go:build windows

package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const readyFile = "manager.ready"

var errRestartPending = errors.New("the new manager is still running but has not confirmed startup")
var managerFiles = []string{runtimePayloadDirectory, "README.md", "COMPATIBILITY.md", "DEVELOPING_MODS.md", "LICENSE", "THIRD_PARTY.md", "THIRD_PARTY_LICENSES.txt", managerVersionName, managerExecutableName, managerChecksumsName}

func managedUpdatePath(name string) bool {
	if strings.HasPrefix(strings.ToLower(name), runtimePayloadDirectory+"/") {
		return true
	}
	for _, base := range managerFiles {
		if base != runtimePayloadDirectory && strings.EqualFold(name, base) {
			return true
		}
	}
	return false
}

func managerUpdatesDir() string {
	root := os.Getenv("LOCALAPPDATA")
	if root == "" {
		root = os.TempDir()
	}
	return filepath.Join(root, "KeeperLoader", "updates")
}

func validManagerStage(stage, target string) bool {
	if !filepath.IsAbs(target) || !strings.EqualFold(filepath.Base(target), managerExecutableName) ||
		!strings.EqualFold(filepath.Dir(stage), managerUpdatesDir()) || !strings.HasPrefix(filepath.Base(stage), loaderVersion+"-") {
		return false
	}
	info, err := os.Lstat(stage)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return false
	}
	for _, pair := range [][2]string{{stage, filepath.Dir(target)}, {filepath.Dir(target), stage}} {
		if rel, e := filepath.Rel(pair[0], pair[1]); e == nil && filepath.IsLocal(rel) {
			return false
		}
	}
	return true
}

func statusFile(target string) string {
	digest := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(target))))
	return filepath.Join(managerUpdatesDir(), fmt.Sprintf("manager-%x.txt", digest[:8]))
}
func recordUpdate(target, message string) {
	_ = writeAtomic(statusFile(target), []byte(time.Now().Format("2006-01-02 15:04:05")+" · "+message), 0600)
}
func updateStatus(target string) string {
	path := statusFile(target)
	if stat, err := os.Stat(path); err != nil || stat.Size() > 4096 {
		return ""
	}
	data, _ := os.ReadFile(path)
	return string(data)
}

func waitForManagerReady(stage string, done <-chan error, timeout time.Duration) error {
	ready := func() bool {
		data, err := os.ReadFile(filepath.Join(stage, readyFile))
		return err == nil && string(data) == loaderVersion
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	poll := time.NewTicker(120 * time.Millisecond)
	defer poll.Stop()
	for !ready() {
		select {
		case <-poll.C:
		case err := <-done:
			if ready() {
				return nil
			}
			if err != nil {
				return fmt.Errorf("manager exited during startup: %w", err)
			}
			return errors.New("manager closed before startup completed")
		case <-timer.C:
			if ready() {
				return nil
			}
			return errRestartPending
		}
	}
	return nil
}

// Earlier managers did not stage the root checksum manifest. Rebuild that
// file only for a legacy handoff. Preserve a supplied manifest byte for byte.
func checkPreparedCopy(root, version string) error {
	value, err := os.ReadFile(filepath.Join(root, managerVersionName))
	if err != nil || strings.TrimSpace(string(value)) != version {
		return errors.New("staged VERSION does not match the manager")
	}
	if err = validateRuntimePayloadForVersion(filepath.Join(root, runtimePayloadDirectory), version); err != nil {
		return err
	}
	path := filepath.Join(root, managerChecksumsName)
	manifest, err := os.ReadFile(path)
	legacy := os.IsNotExist(err)
	var expected map[string]string
	if !legacy {
		if err != nil {
			return err
		}
		expected, err = managerPackageChecksums(string(manifest))
		if err != nil {
			return err
		}
	}
	var sums strings.Builder
	err = filepath.Walk(root, func(p string, info os.FileInfo, e error) error {
		if e != nil {
			return e
		}
		if info.IsDir() || p == path {
			return nil
		}
		name, e := filepath.Rel(root, p)
		if e != nil {
			return e
		}
		name = filepath.ToSlash(name)
		digest, e := fileSHA256(p)
		if e != nil {
			return e
		}
		if legacy {
			fmt.Fprintf(&sums, "%s  %s\r\n", digest, name)
			return nil
		}
		key := strings.ToLower(name)
		if expected[key] != digest {
			return fmt.Errorf("staged file failed verification: %s", name)
		}
		delete(expected, key)
		return nil
	})
	if err != nil {
		return err
	}
	if len(expected) != 0 {
		return errors.New("the staged manager is missing files")
	}
	if legacy {
		return os.WriteFile(path, []byte(sums.String()), 0644)
	}
	return nil
}

// Keep backup and replacement on the same volume. Only move entries owned
// by this manager package, never an existing .previous or .new directory.
func replaceManagerFiles(stage, target, version string, launch func() error) (err error) {
	dir := filepath.Dir(target)
	if !fileExists(target) || !fileExists(filepath.Join(stage, managerExecutableName)) {
		return errors.New("manager executable missing")
	}
	if _, e := os.Lstat(filepath.Join(stage, readyFile)); !os.IsNotExist(e) {
		return errors.New("invalid or reused update staging folder")
	}
	work, err := os.MkdirTemp(dir, ".keeperloader-update-")
	if err != nil {
		return err
	}
	next, old := filepath.Join(work, "next"), filepath.Join(work, "old")
	var saved, installed []string
	defer func() {
		if errors.Is(err, errRestartPending) {
			err = fmt.Errorf("%w. Previous files retained in %s", err, old)
			return
		}
		if err != nil && len(saved)+len(installed) > 0 {
			var undo error
			for i := len(installed) - 1; i >= 0; i-- {
				name := installed[i]
				undo = errors.Join(undo, os.Rename(filepath.Join(dir, name), filepath.Join(next, name)))
			}
			for i := len(saved) - 1; i >= 0; i-- {
				name := saved[i]
				undo = errors.Join(undo, os.Rename(filepath.Join(old, name), filepath.Join(dir, name)))
			}
			if undo != nil {
				err = fmt.Errorf("%w. Restore incomplete. Backup at %s. %v", err, old, undo)
				return
			}
			err = fmt.Errorf("%w. Previous manager files restored", err)
		}
		_ = os.RemoveAll(work)
	}()
	if err = os.Mkdir(old, 0700); err != nil {
		return err
	}
	for _, name := range managerFiles {
		src, dst := filepath.Join(stage, name), filepath.Join(next, name)
		stat, e := os.Lstat(src)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return e
		}
		if stat.Mode()&os.ModeSymlink != 0 || stat.IsDir() != (name == runtimePayloadDirectory) {
			return fmt.Errorf("invalid staged entry %s", name)
		}
		if stat.IsDir() {
			err = copyDirectory(src, dst)
		} else {
			err = copyFile(src, dst)
		}
		if err != nil {
			return err
		}
	}
	if err = checkPreparedCopy(next, version); err != nil {
		return err
	}
	for _, name := range managerFiles {
		src, dst := filepath.Join(next, name), filepath.Join(dir, name)
		if _, e := os.Stat(src); os.IsNotExist(e) {
			continue
		} else if e != nil {
			return e
		}
		if stat, e := os.Lstat(dst); e == nil {
			if stat.Mode()&os.ModeSymlink != 0 || stat.IsDir() != (name == runtimePayloadDirectory) {
				return fmt.Errorf("unexpected destination %s", dst)
			}
			if err = os.Rename(dst, filepath.Join(old, name)); err != nil {
				return err
			}
			saved = append(saved, name)
		} else if !os.IsNotExist(e) {
			return e
		}
		if err = os.Rename(src, dst); err != nil {
			return err
		}
		installed = append(installed, name)
	}
	return launch()
}
