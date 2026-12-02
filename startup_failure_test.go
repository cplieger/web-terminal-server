package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// mainChildEnv makes the test binary run main instead of the tests, so a
// subprocess test exercises the real exit path and the handler setupLogging
// installs.
const mainChildEnv = "WTS_TEST_RUN_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(mainChildEnv) == "1" {
		main()
		return
	}
	m.Run()
}

// runMainChild runs main in a fresh process under the current environment and
// returns its stderr and exit code.
func runMainChild(t *testing.T) (stderr string, code int) {
	t.Helper()
	t.Setenv(mainChildEnv, "1")
	cmd := exec.CommandContext(t.Context(), os.Args[0])
	var out bytes.Buffer
	cmd.Stderr = &out
	err := cmd.Run()
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return out.String(), exitErr.ExitCode()
	}
	if err != nil {
		t.Fatalf("run child: %v", err)
	}
	return out.String(), 0
}

// TestFailedStartLogsAboveTheErrorLevel pins that a failed start is never
// silent: LOG_LEVEL accepts levels above error, and the one failure record
// must still reach stderr, alone, without the password.
func TestFailedStartLogsAboveTheErrorLevel(t *testing.T) {
	const password = "test-password-c41d9e"
	setServerEnv(t, map[string]string{
		"LOG_LEVEL":          "error+1",
		"AUTH_PASSWORD_FILE": "",
		"AUTH_PASSWORD":      password,
	})

	stderr, code := runMainChild(t)

	if code != 1 {
		t.Errorf("exit status = %d, want 1", code)
	}
	if strings.Contains(stderr, password) {
		t.Errorf("stderr carries the password: %q", stderr)
	}
	records := strings.Split(strings.TrimSpace(stderr), "\n")
	if len(records) != 1 || records[0] == "" {
		t.Fatalf("stderr records = %q, want exactly one", records)
	}
	for _, want := range []string{
		"level=ERROR",
		`msg="web-terminal-server exited with error"`,
		"stage=config",
		"AUTH_PASSWORD_FILE",
		"blank",
	} {
		if !strings.Contains(records[0], want) {
			t.Errorf("record = %q, want it to contain %q", records[0], want)
		}
	}
}
