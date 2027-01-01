//go:build windows

package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lxn/walk"
	"golang.org/x/sys/windows"
)

const (
	managerExecutableName = "KeeperLoader-Manager.exe"
	managerVersionName    = "VERSION"
	managerChecksumsName  = "SHA256SUMS.txt"
)

func readZipText(entry *zip.File, limit int64) (string, error) {
	if entry == nil || int64(entry.UncompressedSize64) > limit {
		return "", errors.New("manager update package contains an invalid metadata file")
	}
	input, err := entry.Open()
	if err != nil {
		return "", err
	}
	defer input.Close()
	data, err := io.ReadAll(io.LimitReader(input, limit+1))
	if err != nil {
		return "", err
	}
	if int64(len(data)) > limit {
		return "", errors.New("manager update metadata exceeds its size limit")
	}
	return string(data), nil
}

func extractZipFile(entry *zip.File, destination string, limit int64) error {
	if entry == nil || int64(entry.UncompressedSize64) > limit {
		return errors.New("manager update executable exceeds its size limit")
	}
	input, err := entry.Open()
	if err != nil {
		return err
	}
	defer input.Close()
	if err = os.MkdirAll(filepath.Dir(destination), 0755); err != nil {
		return err
	}
	output, err := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0755)
	if err != nil {
		return err
	}
	written, copyErr := io.Copy(output, io.LimitReader(input, limit+1))
	closeErr := output.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if written > limit {
		_ = os.Remove(destination)
		return errors.New("manager update executable exceeds its size limit")
	}
	return nil
}

func managerPackageChecksums(data string) (map[string]string, error) {
	result := map[string]string{}
	for _, line := range strings.Split(strings.ReplaceAll(data, "\r", ""), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || !sha256Pattern.MatchString(fields[0]) {
			continue
		}
		name := strings.TrimPrefix(fields[len(fields)-1], "*")
		clean, err := normalizedArchivePath(strings.ReplaceAll(name, `\`, "/"))
		if err != nil {
			return nil, fmt.Errorf("manager checksum path rejected: %w", err)
		}
		if _, exists := result[strings.ToLower(clean)]; exists {
			return nil, fmt.Errorf("duplicate checksum for %s", clean)
		}
		result[strings.ToLower(clean)] = strings.ToLower(fields[0])
	}
	if _, ok := result[strings.ToLower(managerExecutableName)]; !ok {
		return nil, errors.New("manager update package has no valid executable checksum")
	}
	for _, name := range requiredRuntimePayloadFiles {
		if _, ok := result[strings.ToLower(runtimePayloadDirectory+"/"+name)]; !ok {
			return nil, fmt.Errorf("manager update package has no checksum for runtime/%s", name)
		}
	}
	return result, nil
}

func prepareManagerUpdate(packagePath, currentVersion, root string) (string, error) {
	archive, err := zip.OpenReader(packagePath)
	if err != nil {
		return "", fmt.Errorf("select the KeeperLoader Windows artifact ZIP: %w", err)
	}
	defer archive.Close()
	if len(archive.File) > 256 {
		return "", errors.New("manager update package contains too many files")
	}
	var executableEntry, versionEntry, checksumEntry *zip.File
	seen := map[string]bool{}
	entries := map[string]*zip.File{}
	var expanded uint64
	for _, entry := range archive.File {
		name, pathErr := normalizedArchivePath(entry.Name)
		if pathErr != nil {
			return "", fmt.Errorf("manager update package rejected: %w", pathErr)
		}
		key := strings.ToLower(name)
		if seen[key] {
			return "", fmt.Errorf("manager update package contains duplicate path %q", name)
		}
		seen[key] = true
		if entry.UncompressedSize64 > 192*1024*1024-expanded {
			return "", errors.New("manager update package exceeds the 192 MB expanded-size limit")
		}
		expanded += entry.UncompressedSize64
		if entry.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("manager update package contains symbolic link %q", name)
		}
		if entry.FileInfo().IsDir() {
			continue
		}
		if !managedUpdatePath(name) {
			return "", fmt.Errorf("unexpected manager file %q", name)
		}
		entries[key] = entry
		switch {
		case strings.EqualFold(name, managerExecutableName):
			executableEntry = entry
		case strings.EqualFold(name, managerVersionName):
			versionEntry = entry
		case strings.EqualFold(name, managerChecksumsName):
			checksumEntry = entry
		}
	}
	if executableEntry == nil || versionEntry == nil || checksumEntry == nil {
		return "", errors.New("manager update package must contain KeeperLoader-Manager.exe, VERSION, and SHA256SUMS.txt")
	}
	versionText, err := readZipText(versionEntry, 128)
	if err != nil {
		return "", err
	}
	newVersion := strings.TrimSpace(versionText)
	parsedNew, err := parseVersion(newVersion)
	if err != nil {
		return "", errors.New("manager update package VERSION is invalid")
	}
	parsedCurrent, _ := parseVersion(currentVersion)
	comparison := compareVersion(parsedNew, parsedCurrent)
	if comparison < 0 {
		return "", fmt.Errorf("manager update package is version %s; a version newer than %s is required", newVersion, currentVersion)
	}
	if comparison == 0 {
		currentPayload, payloadErr := runtimePayloadRoot()
		if payloadErr == nil {
			payloadErr = validateRuntimePayloadForVersion(currentPayload, currentVersion)
		}
		if payloadErr == nil {
			return "", fmt.Errorf("KeeperLoader Manager %s and its runtime payload are already installed", currentVersion)
		}
	}
	checksumText, err := readZipText(checksumEntry, 64*1024)
	if err != nil {
		return "", err
	}
	expectedDigests, err := managerPackageChecksums(checksumText)
	if err != nil {
		return "", err
	}
	for key := range entries {
		if strings.EqualFold(key, managerChecksumsName) {
			continue
		}
		if _, ok := expectedDigests[key]; !ok {
			return "", fmt.Errorf("manager update package contains undeclared file %q", entries[key].Name)
		}
	}
	for key := range expectedDigests {
		if _, ok := entries[key]; !ok {
			return "", fmt.Errorf("manager update package checksum references missing file %q", key)
		}
	}
	if err = os.MkdirAll(root, 0700); err != nil {
		return "", err
	}
	updateDirectory, err := os.MkdirTemp(root, newVersion+"-")
	if err != nil {
		return "", err
	}
	if err = extractZipFile(checksumEntry, filepath.Join(updateDirectory, managerChecksumsName), 64*1024); err != nil {
		_ = os.RemoveAll(updateDirectory)
		return "", err
	}
	for key, digest := range expectedDigests {
		entry := entries[key]
		clean, _ := normalizedArchivePath(entry.Name)
		destination := filepath.Join(updateDirectory, filepath.FromSlash(clean))
		if err = extractZipFile(entry, destination, 64*1024*1024); err != nil {
			_ = os.RemoveAll(updateDirectory)
			return "", err
		}
		actual, hashErr := fileSHA256(destination)
		if hashErr != nil || !strings.EqualFold(actual, digest) {
			_ = os.RemoveAll(updateDirectory)
			return "", fmt.Errorf("manager update file failed its SHA-256 integrity check: %s", key)
		}
	}

	if err = validateRuntimePayloadForVersion(filepath.Join(updateDirectory, runtimePayloadDirectory), newVersion); err != nil {
		_ = os.RemoveAll(updateDirectory)
		return "", fmt.Errorf("manager update runtime rejected: %w", err)
	}
	return updateDirectory, nil
}

func stageManagerUpdate(packagePath string) (string, error) {
	currentExecutable, err := os.Executable()
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(filepath.Base(currentExecutable), managerExecutableName) {
		return "", errors.New("restore the manager's original filename before updating")
	}
	updateDirectory, err := prepareManagerUpdate(packagePath, loaderVersion, managerUpdatesDir())
	if err != nil {
		return "", err
	}
	newVersion, _, _ := strings.Cut(filepath.Base(updateDirectory), "-")
	stagedExecutable := filepath.Join(updateDirectory, managerExecutableName)
	command := exec.Command(stagedExecutable, "--apply-update", currentExecutable, strconv.Itoa(os.Getpid()), updateDirectory)
	command.Dir = updateDirectory
	recordUpdate(currentExecutable, "Waiting for Manager v"+loaderVersion+" to close for update to v"+newVersion+".")
	if err = command.Start(); err != nil {
		_ = os.RemoveAll(updateDirectory)
		recordUpdate(currentExecutable, "Update failed. "+err.Error())
		return "", fmt.Errorf("could not start the verified update: %w", err)
	}
	return newVersion, nil
}

func waitForPID(pid uint32, timeout time.Duration) error {
	handle, err := windows.OpenProcess(windows.SYNCHRONIZE, false, pid)
	if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
		return nil
	}
	if err != nil {
		return err
	}
	defer windows.CloseHandle(handle)
	milliseconds := uint32(timeout / time.Millisecond)
	result, err := windows.WaitForSingleObject(handle, milliseconds)
	if err != nil {
		return err
	}
	if result == uint32(windows.WAIT_TIMEOUT) {
		return errors.New("timed out waiting for the previous manager process to close")
	}
	return nil
}

func applyManagerUpdate(target string, previousPID uint32, stage string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	if previousPID == 0 || !validManagerStage(stage, target) || !strings.EqualFold(self, filepath.Join(stage, managerExecutableName)) {
		return errors.New("invalid manager update location")
	}
	if err = waitForPID(previousPID, 2*time.Minute); err != nil {
		return err
	}
	return replaceManagerFiles(stage, target, loaderVersion, func() error {
		cmd := exec.Command(target, "--update-complete", stage, strconv.Itoa(os.Getpid()))
		cmd.Dir = filepath.Dir(target)
		if err := cmd.Start(); err != nil {
			return err
		}
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		return waitForManagerReady(stage, done, 60*time.Second)
	})
}

var managerStartOnce sync.Once

func confirmManagerStart() (message string) {
	managerStartOnce.Do(func() {
		if len(os.Args) != 4 || os.Args[1] != "--update-complete" {
			return
		}
		stage := filepath.Clean(os.Args[2])
		pid, err := strconv.ParseUint(os.Args[3], 10, 32)
		if err != nil || pid == 0 {
			return
		}
		target, err := os.Executable()
		if err != nil || !validManagerStage(stage, target) {
			return
		}
		installed, e1 := fileSHA256(target)
		staged, e2 := fileSHA256(filepath.Join(stage, managerExecutableName))
		if e1 != nil || e2 != nil || installed != staged {
			return
		}
		if err = writeAtomic(filepath.Join(stage, readyFile), []byte(loaderVersion), 0600); err != nil {
			message = "Could not confirm the manager restart. " + err.Error()
			return
		}
		message = "Manager v" + loaderVersion + " updated and restarted successfully."
		recordUpdate(target, message)
		go func() {
			if waitForPID(uint32(pid), 90*time.Second) == nil {
				_ = os.RemoveAll(stage)
			}
		}()
	})
	return
}

func handleManagerUpdateMode() bool {
	if len(os.Args) < 2 || os.Args[1] != "--apply-update" {
		return false
	}
	if len(os.Args) != 5 {
		walk.MsgBox(nil, "KeeperLoader update failed", "Invalid update arguments.", walk.MsgBoxIconError)
		return true
	}
	target := filepath.Clean(os.Args[2])
	pid, err := strconv.ParseUint(os.Args[3], 10, 32)
	if err == nil {
		err = applyManagerUpdate(target, uint32(pid), filepath.Clean(os.Args[4]))
	}
	if err != nil {
		title := "KeeperLoader update failed"
		if errors.Is(err, errRestartPending) {
			title = "KeeperLoader restart unconfirmed"
		}
		recordUpdate(target, title+". "+err.Error())
		walk.MsgBox(nil, title, err.Error(), walk.MsgBoxIconError)
	}
	return true
}
