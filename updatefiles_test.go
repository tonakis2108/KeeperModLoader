//go:build windows

package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestManagerRestartConfirmation(t *testing.T) {
	stage := t.TempDir()
	done := make(chan error, 1)
	if err := waitForManagerReady(stage, done, time.Millisecond); !errors.Is(err, errRestartPending) {
		t.Fatal(err)
	}
	done <- nil
	if err := waitForManagerReady(stage, done, time.Second); err == nil {
		t.Fatal("exit mistaken for readiness")
	}
	if err := os.WriteFile(filepath.Join(stage, readyFile), []byte(loaderVersion), 0600); err != nil {
		t.Fatal(err)
	}
	if err := waitForManagerReady(stage, done, time.Second); err != nil {
		t.Fatal(err)
	}
}
func TestManagerLocationAndReceipt(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	stage := filepath.Join(managerUpdatesDir(), loaderVersion+"-test")
	if err := os.MkdirAll(stage, 0700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), managerExecutableName)
	other := filepath.Join(t.TempDir(), managerExecutableName)
	if !validManagerStage(stage, target) || validManagerStage(stage, filepath.Join(stage, managerExecutableName)) || validManagerStage(filepath.Dir(target), target) || validManagerStage(stage, target+".other") {
		t.Fatal("invalid update paths")
	}
	recordUpdate(target, "test update")
	if !strings.Contains(updateStatus(target), "test update") || updateStatus(other) != "" {
		t.Fatal("wrong receipt location")
	}
	if managedUpdatePath("other.dll") || managedUpdatePath("VERSION/other") || !managedUpdatePath("runtime/content") {
		t.Fatal("managed paths")
	}
}
func TestManagerUpdateReleaseArchives(t *testing.T) {
	oldZip, newZip := os.Getenv("KL_OLD_ZIP"), os.Getenv("KL_UPDATE_ZIP")
	if oldZip == "" || newZip == "" {
		t.Skip("set KL_OLD_ZIP and KL_UPDATE_ZIP for release integration")
	}
	root := t.TempDir()
	old, err := prepareManagerUpdate(oldZip, "0.9.2", root)
	if err != nil {
		t.Fatal(err)
	}
	stage, err := prepareManagerUpdate(newZip, "0.9.3", root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = prepareManagerUpdate(oldZip, loaderVersion, root); err == nil {
		t.Fatal("accepted downgrade")
	}
	if payload, e := runtimePayloadRoot(); e == nil && validateRuntimePayload(payload) == nil {
		if _, err = prepareManagerUpdate(newZip, loaderVersion, root); err == nil || !strings.Contains(err.Error(), "already installed") {
			t.Fatal("reinstalled current release", err)
		}
	}
	target := filepath.Join(old, managerExecutableName)
	sentinel := filepath.Join(old, "user.txt")
	if err = os.WriteFile(sentinel, []byte("untouched"), 0600); err != nil {
		t.Fatal(err)
	}
	assertInstalled := func(version string) {
		t.Helper()
		data, e := os.ReadFile(sentinel)
		if e != nil || string(data) != "untouched" {
			t.Fatal("unrelated file modified")
		}
		if e = os.Remove(sentinel); e != nil {
			t.Fatal(e)
		}
		if e = checkPreparedCopy(old, version); e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(sentinel, data, 0600); e != nil {
			t.Fatal(e)
		}
	}
	fail := errors.New("simulated launch failure")
	err = replaceManagerFiles(stage, target, loaderVersion, func() error {
		staged, e1 := fileSHA256(filepath.Join(stage, managerExecutableName))
		current, e2 := fileSHA256(target)
		if e1 != nil || e2 != nil || staged != current {
			return errors.New("replacement not installed before relaunch")
		}
		return fail
	})
	if !errors.Is(err, fail) || !strings.Contains(err.Error(), "restored") {
		t.Fatal(err)
	}
	assertInstalled("0.9.3")
	if e := os.WriteFile(filepath.Join(stage, "README.md"), []byte("damaged"), 0600); e != nil {
		t.Fatal(e)
	}
	err = replaceManagerFiles(stage, target, loaderVersion, func() error { t.Fatal("launched damaged update"); return nil })
	if err == nil || !strings.Contains(err.Error(), "verification") {
		t.Fatal(err)
	}
	assertInstalled("0.9.3")
	stage, err = prepareManagerUpdate(newZip, "0.9.3", root)
	if err != nil {
		t.Fatal(err)
	}
	if err = replaceManagerFiles(stage, target, loaderVersion, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	assertInstalled(loaderVersion)
	t.Log("verified upgrade, failed launch rollback, damaged staging rejection and unrelated file preservation")
	if err = os.Remove(filepath.Join(stage, managerChecksumsName)); err != nil {
		t.Fatal(err)
	}
	err = replaceManagerFiles(stage, target, loaderVersion, func() error { return errRestartPending })
	if !errors.Is(err, errRestartPending) {
		t.Fatal(err)
	}
	backups, e := filepath.Glob(filepath.Join(old, ".keeperloader-update-*", "old"))
	if e != nil || len(backups) != 1 || !strings.Contains(err.Error(), backups[0]) {
		t.Fatal("backup missing", err)
	}
	if e = checkPreparedCopy(backups[0], loaderVersion); e != nil {
		t.Fatal(e)
	}
	if e = os.RemoveAll(filepath.Dir(backups[0])); e != nil {
		t.Fatal(e)
	}
	assertInstalled(loaderVersion)
	t.Log("legacy staging and unconfirmed startup with retained backup verified")
}
