package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/cplieger/go/httpserver/v2"
	"github.com/cplieger/go/slogx/capture"
)

// mainChildEnv and mainChildArg together make the test binary run main instead
// of the tests, so a subprocess test exercises the real exit path and the
// handler setupLogging installs. Both are required, so an exported marker alone
// never turns a plain go test run into a server.
const (
	mainChildEnv = "WTS_TEST_RUN_MAIN"
	mainChildArg = "-wts-test-run-main"
)

func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == mainChildArg && os.Getenv(mainChildEnv) == "1" {
		os.Args = os.Args[:1]
		main()
		return
	}
	m.Run()
}

// runMainChild runs main in a fresh process under the current environment and
// returns its stderr records and exit code. The bound fails a child that
// started serving instead of hanging the run until go test's own timeout.
func runMainChild(t *testing.T) (stderr string, records []map[string]string, code int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], mainChildArg)
	cmd.Env = append(os.Environ(), mainChildEnv+"=1")
	var out bytes.Buffer
	cmd.Stderr = &out
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("child did not exit: %v (stderr %q)", ctx.Err(), out.String())
	}
	code = 0
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		code = exitErr.ExitCode()
	} else if err != nil {
		t.Fatalf("run child: %v", err)
	}
	for line := range strings.Lines(out.String()) {
		records = append(records, logfmtFields(t, strings.TrimSuffix(line, "\n")))
	}
	return out.String(), records, code
}

// logfmtFields parses one slog text record into its fields, so an assertion
// compares a whole value: a substring check would let level=ERROR+1 pass for
// level=ERROR.
func logfmtFields(t *testing.T, line string) map[string]string {
	t.Helper()
	fields := map[string]string{}
	for line != "" {
		key, rest, ok := strings.Cut(line, "=")
		if !ok {
			t.Fatalf("record %q has a field with no value", line)
		}
		var val string
		if strings.HasPrefix(rest, `"`) {
			quoted, err := strconv.QuotedPrefix(rest)
			if err != nil {
				t.Fatalf("record field %s: %v", key, err)
			}
			val, _ = strconv.Unquote(quoted)
			rest = rest[len(quoted):]
		} else {
			val, rest, _ = strings.Cut(rest, " ")
			rest = " " + rest
		}
		fields[key] = val
		line = strings.TrimPrefix(rest, " ")
	}
	return fields
}

const failedStartMsg = "web-terminal-server exited with error"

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

	stderr, records, code := runMainChild(t)

	if code != 1 {
		t.Errorf("exit status = %d, want 1", code)
	}
	if strings.Contains(stderr, password) {
		t.Errorf("stderr carries the password: %q", stderr)
	}
	if len(records) != 1 {
		t.Fatalf("stderr = %q, want exactly one record", stderr)
	}
	rec := records[0]
	for key, want := range map[string]string{"level": "ERROR", "msg": failedStartMsg, "stage": stageConfig} {
		if rec[key] != want {
			t.Errorf("record %s = %q, want %q", key, rec[key], want)
		}
	}
	for _, want := range []string{"AUTH_PASSWORD_FILE", "blank"} {
		if !strings.Contains(rec["error"], want) {
			t.Errorf("record error = %q, want it to contain %q", rec["error"], want)
		}
	}
}

// enabledSampler is an error whose Error, called while the failure record is
// formatted, samples the shared logger: a level lowered for the record and
// restored before reportStartupFailure returns shows up only here.
type enabledSampler struct {
	logger            *slog.Logger
	sampled, enabled  bool
	replacedMidRecord bool
}

func (e *enabledSampler) Error() string {
	e.sampled = true
	e.enabled = e.enabled || slog.Default().Enabled(context.Background(), slog.LevelError)
	e.replacedMidRecord = e.replacedMidRecord || slog.Default() != e.logger
	return "sampled"
}

// TestStartupFailureLeavesTheSharedLoggerAlone pins that the failure record
// never lowers or replaces the logger setupLogging installed, which would let
// an unrelated ERROR past an operator's level above error.
func TestStartupFailureLeavesTheSharedLoggerAlone(t *testing.T) {
	capture.SwapDefault(t, slog.Default()) // restores the test's logger after setupLogging's
	setServerEnv(t, map[string]string{"LOG_LEVEL": "error+1"})
	setupLogging()
	installed := slog.Default()
	if installed.Enabled(t.Context(), slog.LevelError) {
		t.Fatal("setupLogging at error+1 enables ERROR")
	}
	sampler := &enabledSampler{logger: installed}
	var out bytes.Buffer

	reportStartupFailure(&out, atStage(stageConfig, sampler))

	if !sampler.sampled {
		t.Fatalf("the record never formatted its error (wrote %q)", out.String())
	}
	if sampler.enabled || sampler.replacedMidRecord {
		t.Errorf("while the record was written: shared ERROR enabled = %v, logger replaced = %v; want neither",
			sampler.enabled, sampler.replacedMidRecord)
	}
	if slog.Default() != installed {
		t.Error("reportStartupFailure replaced the shared logger")
	}
	if slog.Default().Enabled(t.Context(), slog.LevelError) {
		t.Error("the shared logger now enables ERROR")
	}
	if rec := logfmtFields(t, strings.TrimSpace(out.String())); rec["level"] != "ERROR" || rec["msg"] != failedStartMsg {
		t.Errorf("record = %q, want one ERROR %q", out.String(), failedStartMsg)
	}
}

// TestStartupOutputNeverCarriesASettingValue pins that no startup error or
// warning echoes a setting: a miswired compose variable can put the password
// on any of them (CWE-532). Each case puts a credential where the operator
// would have meant something else, and where the password too when it is set,
// and fails the start with the case's reason.
func TestStartupOutputNeverCarriesASettingValue(t *testing.T) {
	const credential = "hunter2-cred-7f3a91"
	// Credentials that parse, so they meet the range checks; the duration's
	// String() reprints its digits.
	const numeric, duration = "-7039187", "-2039187h"
	for name, tc := range map[string]struct {
		env    map[string]string
		stage  string
		value  string
		reason string
		// warning, when set, is a WARN record that must name LISTEN_ADDR.
		warning string
	}{
		"WORK_DIR missing": {
			env:   map[string]string{"WORK_DIR": "/" + credential, "AUTH_PASSWORD": credential},
			stage: stageConfig, value: credential, reason: "WORK_DIR does not exist",
		},
		"LISTEN_ADDR portless with a password": {
			env:   map[string]string{"LISTEN_ADDR": credential, "AUTH_PASSWORD": credential},
			stage: stageListen, value: credential, reason: "cannot listen on LISTEN_ADDR: missing port in address",
		},
		"LISTEN_ADDR portless without a password": {
			env:   map[string]string{"LISTEN_ADDR": credential},
			stage: stageListen, value: credential, reason: "cannot listen on LISTEN_ADDR: missing port in address",
			warning: "LISTEN_ADDR is a non-loopback address and there is NO authentication",
		},
		"SCROLLBACK unparseable": {
			env:   map[string]string{"SCROLLBACK": credential, "AUTH_PASSWORD": credential},
			stage: stageConfig, value: credential, reason: "SCROLLBACK must be an integer >= 0",
		},
		"SCROLLBACK negative": {
			env:   map[string]string{"SCROLLBACK": numeric, "AUTH_PASSWORD": numeric},
			stage: stageConfig, value: numeric[1:], reason: "SCROLLBACK must be an integer >= 0",
		},
		"IDLE_TIMEOUT unparseable": {
			env:   map[string]string{"IDLE_TIMEOUT": credential, "AUTH_PASSWORD": credential},
			stage: stageConfig, value: credential, reason: "IDLE_TIMEOUT must be a non-negative Go duration",
		},
		"IDLE_TIMEOUT negative": {
			env:   map[string]string{"IDLE_TIMEOUT": duration, "AUTH_PASSWORD": duration},
			stage: stageConfig, value: duration[1:8], reason: "IDLE_TIMEOUT must be a non-negative Go duration",
		},
		"AUTH_PASSWORD_FILE missing": {
			env:   map[string]string{"AUTH_PASSWORD_FILE": "/" + credential, "AUTH_PASSWORD": credential},
			stage: stageConfig, value: credential, reason: "AUTH_PASSWORD_FILE",
		},
	} {
		t.Run(name, func(t *testing.T) {
			setServerEnv(t, tc.env)

			stderr, records, code := runMainChild(t)

			if code != 1 {
				t.Errorf("exit status = %d, want 1 (stderr %q)", code, stderr)
			}
			if strings.Contains(stderr, tc.value) {
				t.Errorf("stderr carries the setting's value %q: %q", tc.value, stderr)
			}
			var failures, warnings int
			for _, rec := range records {
				switch {
				case rec["msg"] == failedStartMsg:
					failures++
					if rec["level"] != "ERROR" || rec["stage"] != tc.stage || !strings.Contains(rec["error"], tc.reason) {
						t.Errorf("failure record %v, want level ERROR, stage %s and the reason %q", rec, tc.stage, tc.reason)
					}
				case tc.warning != "" && rec["msg"] == tc.warning:
					warnings++
				}
			}
			if failures != 1 {
				t.Errorf("stderr = %q, want one %q record", stderr, failedStartMsg)
			}
			if tc.warning != "" && warnings != 1 {
				t.Errorf("stderr = %q, want one %q warning", stderr, tc.warning)
			}
		})
	}
}

// TestListenFailureNamesTheKeyAndAFixedReason pins the translation of each
// bind failure shape: the wrapped net errors quote the address.
func TestListenFailureNamesTheKeyAndAFixedReason(t *testing.T) {
	const credential = "hunter2-cred-7f3a91"
	wrap := func(err error) error { return fmt.Errorf("httpserver: LISTEN_ADDR %q: %w", credential, err) }
	opErr := func(errno syscall.Errno) error {
		return wrap(&net.OpError{Op: "listen", Net: "tcp", Err: &os.SyscallError{Syscall: "bind", Err: errno}})
	}
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	for name, tc := range map[string]struct {
		ctx  context.Context
		err  error
		want string
	}{
		"port in use":  {ctx: t.Context(), err: opErr(syscall.EADDRINUSE), want: "port already in use"},
		"other errno":  {ctx: t.Context(), err: opErr(syscall.EACCES), want: syscall.EACCES.Error()},
		"missing port": {ctx: t.Context(), err: wrap(&net.AddrError{Err: "missing port in address", Addr: credential}), want: "missing port in address"},
		"unresolvable": {ctx: t.Context(), err: wrap(&net.DNSError{Err: "no such host", Name: credential, IsNotFound: true}), want: "does not resolve"},
		"lookup timed out": {
			ctx: t.Context(), err: wrap(&net.DNSError{Err: "i/o timeout", Name: credential, IsTimeout: true}), want: "lookup timed out",
		},
		"lookup failed temporarily": {
			ctx: t.Context(), err: wrap(&net.DNSError{Err: "server misbehaving", Name: credential, IsTemporary: true}),
			want: "lookup failed temporarily",
		},
		"interrupted": {ctx: canceled, err: wrap(context.Canceled), want: "interrupted"},
		// A signal arriving while a bind fails for its own reason.
		"bind failure beside a cancellation": {ctx: canceled, err: opErr(syscall.EACCES), want: syscall.EACCES.Error()},
		"unknown shape":                      {ctx: t.Context(), err: errors.New(credential), want: "cannot be bound"},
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

// credentialAddr is a listener address with a credential in it, as a
// miswired LISTEN_ADDR would give after a successful bind.
type credentialAddr struct{}

func (credentialAddr) Network() string { return "tcp" }
func (credentialAddr) String() string  { return "127.0.0.1:7039187-hunter2" }

// failingListener answers Accept with a temporary EMFILE, which net/http logs
// and retries, then a permanent EPERM, which ends Serve. Go's TCPListener puts
// the local address in both *net.OpError values.
type failingListener struct{ accepts atomic.Int32 }

func (l *failingListener) Accept() (net.Conn, error) {
	errno := syscall.EMFILE
	if l.accepts.Add(1) > 1 {
		errno = syscall.EPERM
	}
	return nil, &net.OpError{Op: "accept", Net: "tcp", Addr: credentialAddr{}, Err: &os.SyscallError{Syscall: "accept4", Err: errno}}
}

func (*failingListener) Close() error {
	return &net.OpError{Op: "close", Net: "tcp", Addr: credentialAddr{}, Err: &os.SyscallError{Syscall: "close", Err: syscall.EIO}}
}

func (*failingListener) Addr() net.Addr { return credentialAddr{} }

// TestServeErrorsNeverCarryTheAddress pins that a listener failure after a
// successful bind, the retried line net/http logs and the final stage=serve
// record alike, names LISTEN_ADDR and the errno but never the address.
func TestServeErrorsNeverCarryTheAddress(t *testing.T) {
	const credential = "7039187-hunter2"
	var logged bytes.Buffer
	capture.SwapDefault(t, slog.New(slog.NewTextHandler(&logged, nil)))
	inner := &failingListener{}
	srv := httpserver.New(http.NotFoundHandler(), httpserver.WithSlogErrorLog(slog.LevelError))

	err := httpserver.Run(t.Context(), srv, valueFreeListener{inner})
	var record bytes.Buffer
	reportStartupFailure(&record, atStage(stageServe, fmt.Errorf("http server exited: %w", err)))

	if inner.accepts.Load() != 2 {
		t.Errorf("Accept calls = %d, want 2: the temporary error must still be retried", inner.accepts.Load())
	}
	if !strings.Contains(logged.String(), "LISTEN_ADDR listener accept failed: "+syscall.EMFILE.Error()) {
		t.Errorf("retry log = %q, want the EMFILE named under LISTEN_ADDR", logged.String())
	}
	if !strings.Contains(record.String(), "LISTEN_ADDR listener accept failed: "+syscall.EPERM.Error()) {
		t.Errorf("record = %q, want the EPERM named under LISTEN_ADDR", record.String())
	}
	if !errors.Is(err, syscall.EPERM) {
		t.Errorf("Run() = %v, want the errno reachable with errors.Is", err)
	}
	for _, out := range []string{logged.String(), record.String(), valueFreeListener{inner}.Close().Error()} {
		if strings.Contains(out, credential) {
			t.Errorf("output %q carries the address", out)
		}
	}
}
