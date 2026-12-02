package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
