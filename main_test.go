package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	kit "github.com/cplieger/web-terminal-engine/terminalapp/terminalapptest"
)

var binary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "web-terminal-server-")
	if err == nil {
		binary, err = kit.Build(dir)
	}
	if err != nil {
		panic(err)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func opened(t *testing.T, env ...string) (h *kit.Home, key string) {
	t.Helper()
	h = kit.New(t, binary, env...)
	h.Start()
	h.SetUp()
	return h, h.Key("everything", "view", "screen", "tabs", "commands", "settings")
}

// A new terminal runs what the settings say, in their folder, from the save on.
func TestTheShellIsASetting(t *testing.T) {
	h, key := opened(t)
	h.Dial(h.Open(key), key).Type("echo in-$((6*7))-$0\n")
	folder := t.TempDir()
	h.Save("/settings/shell", key, kit.Object{"command": "/bin/sh -c 'echo.it' x", "folder": folder})
	h.Save("/settings/shell", key, kit.Object{"command": "/bin/pwd -P", "folder": folder})
	real, err := filepath.EvalSymlinks(folder)
	if err != nil {
		t.Fatal(err)
	}
	h.Dial(h.Open(key), key).Shows(filepath.Base(real))
	if log := h.Stop(); strings.Contains(log, "/bin/pwd") {
		t.Errorf("the log has the command, which can hold a secret:\n%s", log)
	}
}

func TestAShellThatCannotRunIsRefusedAtItsField(t *testing.T) {
	h, key := opened(t)
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct{ command, folder, code string }{
		"no command":        {"  ", "", `"required"`},
		"an unknown one":    {"no-such-shell --login", "", `"command_not_found"`},
		"a missing folder":  {"/bin/sh", filepath.Join(file, "x"), `"folder_not_there"`},
		"a file":            {"/bin/sh", file, `"folder_not_there"`},
		"a relative folder": {"/bin/sh", "tmp", `"folder_not_there"`},
	} {
		t.Run(name, func(t *testing.T) {
			status, answer := h.Try("PUT", "/settings/shell", key, kit.Object{"value": kit.Object{"command": tc.command, "folder": tc.folder}}, "If-Match", h.Tag("/settings/shell", key))
			if status != 400 || !strings.Contains(string(answer), tc.code) {
				t.Errorf("the save answers %d %s, want 400 with %s", status, answer, tc.code)
			}
		})
	}
}

func TestTheCommandLineTakesABackupBack(t *testing.T) {
	h := kit.New(t, binary)
	h.Start()
	secret := h.SetUp()
	h.TakesABackupBack(h.Key("everything", "view", "settings"), secret)
}

// Whoever changes the shell runs commands: neither right is enough by itself.
func TestTheShellAsksForBothRights(t *testing.T) {
	h, key := opened(t)
	tag := h.Tag("/settings/shell", key)
	body := kit.Object{"value": kit.Object{"command": "/bin/sh", "folder": ""}}
	h.Refused(403, "auth_right_required", "PUT", "/settings/shell", h.Key("settings", "view", "settings"), body, "If-Match", tag)
	h.Refused(403, "right_missing", "PUT", "/settings/shell", h.Key("commands", "view", "commands"), body, "If-Match", tag)
	h.Call(200, "PUT", "/settings/shell", key, body, nil, "If-Match", tag)
}

// After an update a stored value can be one that this version does not take. No terminal then
// starts another command than the one that somebody has chosen.
func TestASettingThatNoLongerCountsStartsNoShell(t *testing.T) {
	h, key := opened(t)
	h.Save("/settings/shell", key, kit.Object{"command": "/bin/cat", "folder": ""})
	h.Stop()
	h.Spoil("senechal", `update settings_sections set body = replace(body, '"folder":""', '"folder":7') where name = 'shell'`)
	h.Start()
	h.Refused(503, "terminal_not_ready", "POST", "/terminals", key, kit.Object{"id": kit.NewID()})
	h.Save("/settings/shell", key, kit.Object{"command": "/bin/cat", "folder": ""})
	h.Open(key)
}

// A compose file of today still starts the app. The log names what counts for nothing now, and
// never a value of it.
func TestAnOldComposeFileStartsTheApp(t *testing.T) {
	h, _ := opened(t, "AUTH_PASSWORD=sentinel-made-up", "IDLE_TIMEOUT=2h", "MAX_SESSIONS=nonsense")
	log := h.Stop()
	if !strings.Contains(log, `"msg":"app.env.not_read"`) || !strings.Contains(log, `"IDLE_TIMEOUT","MAX_SESSIONS","AUTH_PASSWORD"`) || strings.Contains(log, "sentinel-made-up") {
		t.Errorf("the log:\n%s", log)
	}
}

// On the day the file with the settings is damaged, its owner still gets in.
func TestADamagedFileLeavesTheSignIn(t *testing.T) {
	h := kit.New(t, binary)
	h.Start()
	secret := h.SetUp()
	h.OutlivesADamagedFile(h.Key("everything", "view", "screen", "tabs", "commands", "settings"), secret)
}
