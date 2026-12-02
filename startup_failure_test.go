package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/cplieger/go/slogx/capture"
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
// returns its stderr and exit code. The bound fails a child that started
// serving instead of hanging the run until go test's own timeout.
func runMainChild(t *testing.T) (stderr string, code int) {
	t.Helper()
	t.Setenv(mainChildEnv, "1")
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0])
	var out bytes.Buffer
	cmd.Stderr = &out
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("child did not exit: %v (stderr %q)", ctx.Err(), out.String())
	}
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

// TestStartupFailureLeavesTheSharedLoggerAlone pins that the failure record
// never lowers or replaces the shared logger, which would let an unrelated
// ERROR past an operator's level above error.
func TestStartupFailureLeavesTheSharedLoggerAlone(t *testing.T) {
	var buf bytes.Buffer
	capture.SwapDefault(t, slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelError + 1})))
	before := slog.Default()

	reportStartupFailure(atStage(stageConfig, errors.New("x")))

	if slog.Default() != before {
		t.Fatal("reportStartupFailure replaced the shared logger")
	}
	if slog.Default().Enabled(t.Context(), slog.LevelError) {
		t.Error("the shared logger now enables ERROR")
	}
	slog.Error("unrelated")
	if buf.Len() != 0 {
		t.Errorf("the shared logger wrote %q, want nothing", buf.String())
	}
}

// TestStartupOutputNeverCarriesASettingValue pins that no startup error or
// warning echoes a setting: a miswired compose variable can put the password
// on any of them (CWE-532). Each case puts a credential where the operator
// would have meant something else and fails the start.
func TestStartupOutputNeverCarriesASettingValue(t *testing.T) {
	const credential = "hunter2-cred-7f3a91"
	// Credentials that parse, so they meet the range checks; the duration's
	// String() reprints its digits.
	const numeric, duration = "-7039187", "-2039187h"
	for name, tc := range map[string]struct {
		env   map[string]string
		stage string
		value string
		// reason, when set, must reach stderr through the real error chain.
		reason string
	}{
		"WORK_DIR missing": {env: map[string]string{"WORK_DIR": "/" + credential}, stage: "stage=config", value: credential},
		"LISTEN_ADDR portless": {
			env: map[string]string{"LISTEN_ADDR": credential}, stage: "stage=listen", value: credential,
			reason: "missing port in address",
		},
		"SCROLLBACK unparseable": {env: map[string]string{"SCROLLBACK": credential}, stage: "stage=config", value: credential},
		"SCROLLBACK negative":    {env: map[string]string{"SCROLLBACK": numeric}, stage: "stage=config", value: numeric[1:]},
		"IDLE_TIMEOUT unparseable": {
			env: map[string]string{"IDLE_TIMEOUT": credential}, stage: "stage=config", value: credential,
		},
		"IDLE_TIMEOUT negative": {env: map[string]string{"IDLE_TIMEOUT": duration}, stage: "stage=config", value: duration[1:8]},
	} {
		t.Run(name, func(t *testing.T) {
			setServerEnv(t, tc.env)

			stderr, code := runMainChild(t)

			if code != 1 {
				t.Errorf("exit status = %d, want 1 (stderr %q)", code, stderr)
			}
			if !strings.Contains(stderr, tc.stage) {
				t.Errorf("stderr = %q, want a %s failure", stderr, tc.stage)
			}
			if strings.Contains(stderr, tc.value) {
				t.Errorf("stderr carries the setting's value %q: %q", tc.value, stderr)
			}
			if tc.reason != "" && !strings.Contains(stderr, tc.reason) {
				t.Errorf("stderr = %q, want the reason %q", stderr, tc.reason)
			}
		})
	}
}

// TestListenFailureNamesTheKeyAndAFixedReason pins the translation of each
// bind failure shape: the wrapped net errors quote the address.
func TestListenFailureNamesTheKeyAndAFixedReason(t *testing.T) {
	const credential = "hunter2-cred-7f3a91"
	opErr := func(err error) error {
		return fmt.Errorf("httpserver: LISTEN_ADDR %q: %w", credential, &net.OpError{
			Op: "listen", Net: "tcp", Err: &os.SyscallError{Syscall: "bind", Err: err},
		})
	}
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	for name, tc := range map[string]struct {
		ctx  context.Context
		err  error
		want string
	}{
		"port in use":   {ctx: t.Context(), err: opErr(syscall.EADDRINUSE), want: "port already in use"},
		"other errno":   {ctx: t.Context(), err: opErr(syscall.EACCES), want: syscall.EACCES.Error()},
		"missing port":  {ctx: t.Context(), err: &net.AddrError{Err: "missing port in address", Addr: credential}, want: "missing port in address"},
		"unresolvable":  {ctx: t.Context(), err: &net.DNSError{Err: "no such host", Name: credential}, want: "does not resolve"},
		"interrupted":   {ctx: canceled, err: context.Canceled, want: "interrupted"},
		"unknown shape": {ctx: t.Context(), err: errors.New(credential), want: "cannot be bound"},
	} {
		t.Run(name, func(t *testing.T) {
			got := listenFailure(tc.ctx, tc.err).Error()
			if !strings.HasPrefix(got, "cannot listen on LISTEN_ADDR: ") || !strings.Contains(got, tc.want) {
				t.Errorf("listenFailure() = %q, want LISTEN_ADDR and %q", got, tc.want)
			}
			if strings.Contains(got, credential) {
				t.Errorf("listenFailure() = %q carries the address", got)
			}
		})
	}
}
