package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

// A WORK_DIR one byte short of PATH_MAX passes Stat and chdir, so the search
// check must not lengthen it.
func TestLoadConfigAcceptsAWorkDirNearPathMax(t *testing.T) {
	const pathMax = 4096 // Linux PATH_MAX, the terminating NUL included
	dir := t.TempDir()
	for len(dir) < pathMax-2 {
		name := strings.Repeat("d", min(200, pathMax-2-len(dir)-1))
		dir = filepath.Join(dir, name)
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatalf("Mkdir at %d bytes: %v", len(dir), err)
		}
	}
	setServerEnv(t, map[string]string{"WORK_DIR": dir})
	if _, err := loadConfig(); err != nil {
		t.Fatalf("loadConfig() with a %d-byte WORK_DIR = %v, want nil", len(dir), err)
	}
}

// Root passes every mode bit, so the denied search is injected: the refusal must
// name the shape, wrap the errno and leave the path out.
func TestCheckWorkDirRefusesADeniedSearch(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "hunter2-cred-7f3a91")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	saved := workDirSearch
	t.Cleanup(func() { workDirSearch = saved })
	workDirSearch = func(string) error { return unix.EACCES }

	err := checkWorkDir(dir)

	if err == nil {
		t.Fatal("checkWorkDir() with search denied = nil, want an error")
	}
	if want := "WORK_DIR cannot be entered: "; !strings.HasPrefix(err.Error(), want) {
		t.Errorf("checkWorkDir() = %q, want it to start with %q", err, want)
	}
	if !errors.Is(err, unix.EACCES) {
		t.Errorf("checkWorkDir() = %q, want it to wrap EACCES", err)
	}
	if strings.Contains(err.Error(), "hunter2") {
		t.Errorf("checkWorkDir() = %q carries the path", err)
	}
}
