package main

import (
	"bufio"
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
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/cplieger/go/httpserver/v3"
	"github.com/cplieger/go/slogx/capture"
)

// mainChildEnv and mainChildArg together make the test binary run main instead
// of the tests, so a subprocess test exercises the real exit path and the
// handler setupLogging installs. Both are required, so an exported marker alone
// never turns a plain go test run into a server. Arguments after mainChildArg
// are main's own.
const (
	mainChildEnv = "WTS_TEST_RUN_MAIN"
	mainChildArg = "-wts-test-run-main"
	// mainChildListenerEnv names a fakeListeners entry the child's listen
	// wraps instead of binding LISTEN_ADDR.
	mainChildListenerEnv = "WTS_TEST_LISTENER"
)

func TestMain(m *testing.M) {
	if len(os.Args) >= 2 && os.Args[1] == mainChildArg && os.Getenv(mainChildEnv) == "1" {
		os.Args = append(os.Args[:1], os.Args[2:]...)
		if name := os.Getenv(mainChildListenerEnv); name != "" {
			fake, ok := fakeListeners[name]
			if !ok {
				panic("unknown " + mainChildListenerEnv + " " + name)
			}
			bind = func(context.Context, string) (net.Listener, error) { return fake(), nil }
		}
		main()
		return
	}
	m.Run()
}

// childRun shapes one runMainChild call.
type childRun struct {
	args []string
	// plain marks stderr as plain text, as the health command writes, rather
	// than log records.
	plain bool
	// onRecord sees each record as the child writes it, so a test can signal
	// the child once it reaches a state.
	onRecord func(rec map[string]string, child *os.Process)
}

// runMainChild runs main in a fresh process under the current environment and
// returns its stderr, its records and its exit code. The bound fails a child
// that never exits, such as one serving or retrying forever, instead of
// hanging the run until go test's own timeout.
func runMainChild(t *testing.T, run childRun) (stderr string, records []map[string]string, code int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], append([]string{mainChildArg}, run.args...)...)
	cmd.Env = append(os.Environ(), mainChildEnv+"=1")
	pipe, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatalf("start child: %v", err)
	}
	var out strings.Builder
	lines := bufio.NewScanner(pipe)
	for lines.Scan() {
		out.WriteString(lines.Text() + "\n")
		if run.plain {
			continue
		}
		rec := logfmtFields(t, lines.Text())
		records = append(records, rec)
		if run.onRecord != nil {
			run.onRecord(rec, cmd.Process)
		}
	}
	err = cmd.Wait()
	if ctx.Err() != nil {
		t.Fatalf("child did not exit: %v (stderr %q)", ctx.Err(), out.String())
	}
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		code = exitErr.ExitCode()
	} else if err != nil {
		t.Fatalf("run child: %v", err)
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

	stderr, records, code := runMainChild(t, childRun{})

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
			stage: stageConfig, value: credential,
			reason: "AUTH_PASSWORD_FILE: secret file could not be read: open: " + syscall.ENOENT.Error(),
		},
	} {
		t.Run(name, func(t *testing.T) {
			setServerEnv(t, tc.env)

			stderr, records, code := runMainChild(t, childRun{})

			if code != 1 {
				t.Errorf("exit status = %d, want 1 (stderr %q)", code, stderr)
			}
			if strings.Contains(stderr, tc.value) {
				t.Errorf("stderr carries the setting's value %q: %q", tc.value, stderr)
			}
			var errorRecords, failures, warnings int
			for _, rec := range records {
				if rec["level"] == "ERROR" {
					errorRecords++
				}
				switch {
				case rec["msg"] == failedStartMsg:
					failures++
					if rec["level"] != "ERROR" || rec["stage"] != tc.stage || !strings.Contains(rec["error"], tc.reason) {
						t.Errorf("failure record %v, want level ERROR, stage %s and the reason %q", rec, tc.stage, tc.reason)
					}
				case tc.warning != "" && rec["msg"] == tc.warning:
					warnings++
					if rec["level"] != "WARN" {
						t.Errorf("warning record %v, want level WARN", rec)
					}
				}
			}
			if failures != 1 || errorRecords != 1 {
				t.Errorf("stderr = %q, want one %q record and no other ERROR", stderr, failedStartMsg)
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

const addrCredential = "7039187-hunter2"

func (credentialAddr) Network() string { return "tcp" }
func (credentialAddr) String() string  { return "127.0.0.1:" + addrCredential }

// opError is the error Go's TCPListener gives, with the local address in it.
func opError(op string, errno syscall.Errno) error {
	return &net.OpError{Op: op, Net: "tcp", Addr: credentialAddr{}, Err: &os.SyscallError{Syscall: op, Err: errno}}
}

// failingListener answers Accept with a temporary EMFILE, which net/http logs
// and retries, then a permanent EPERM, which ends Serve.
type failingListener struct{ accepts atomic.Int32 }

func (l *failingListener) Accept() (net.Conn, error) {
	if l.accepts.Add(1) > 1 {
		return nil, opError("accept", syscall.EPERM)
	}
	return nil, opError("accept", syscall.EMFILE)
}

func (*failingListener) Close() error   { return nil }
func (*failingListener) Addr() net.Addr { return credentialAddr{} }

// closeFailingListener blocks Accept until Close, which fails with EIO, so a
// shutdown returns the Close error. Shutdown closes only a listener Serve has
// reached, so the first Accept closes accepting and logs acceptingMsg.
type closeFailingListener struct {
	once, accept      sync.Once
	closed, accepting chan struct{}
}

const acceptingMsg = "test listener accepting"

func newCloseFailingListener() *closeFailingListener {
	return &closeFailingListener{closed: make(chan struct{}), accepting: make(chan struct{})}
}

func (l *closeFailingListener) Accept() (net.Conn, error) {
	l.accept.Do(func() {
		slog.Info(acceptingMsg)
		close(l.accepting)
	})
	<-l.closed
	return nil, opError("accept", syscall.EINVAL)
}

func (l *closeFailingListener) Close() error {
	l.once.Do(func() { close(l.closed) })
	return opError("close", syscall.EIO)
}

func (*closeFailingListener) Addr() net.Addr { return credentialAddr{} }

// fakeListeners are the listeners a main child can be handed in place of a
// bind, by name in mainChildListenerEnv.
var fakeListeners = map[string]func() net.Listener{
	"accept-fails": func() net.Listener { return &failingListener{} },
	"close-fails":  func() net.Listener { return newCloseFailingListener() },
}

// listenOver makes listen wrap ln instead of binding, for the test's lifetime.
func listenOver(t *testing.T, ln net.Listener) net.Listener {
	t.Helper()
	prev := bind
	bind = func(context.Context, string) (net.Listener, error) { return ln, nil }
	t.Cleanup(func() { bind = prev })
	wrapped, err := listen(t.Context(), ":7681")
	if err != nil {
		t.Fatal(err)
	}
	return wrapped
}

// TestServeErrorsKeepTheirCause pins that the listener listen returns keeps
// net/http's retry of a temporary Accept error and every error's cause.
func TestServeErrorsKeepTheirCause(t *testing.T) {
	capture.SwapDefault(t, slog.New(slog.DiscardHandler))
	t.Run("accept", func(t *testing.T) {
		inner := &failingListener{}
		// The bound stops a retry that never ends; Run then returns nil.
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		err := httpserver.Run(ctx, httpserver.New(http.NotFoundHandler()), listenOver(t, inner))
		if inner.accepts.Load() != 2 {
			t.Errorf("Accept calls = %d, want 2: the temporary error must still be retried", inner.accepts.Load())
		}
		if !errors.Is(err, syscall.EPERM) {
			t.Errorf("Run() = %v, want the EPERM reachable with errors.Is", err)
		}
	})
	t.Run("close on shutdown", func(t *testing.T) {
		inner := newCloseFailingListener()
		ctx, cancel := context.WithCancel(t.Context())
		go func() { <-inner.accepting; cancel() }()
		err := httpserver.Run(ctx, httpserver.New(http.NotFoundHandler()), listenOver(t, inner))
		if !errors.Is(err, syscall.EIO) {
			t.Errorf("Run() = %v, want the Close EIO reachable with errors.Is", err)
		}
	})
}

// TestServeFailureRecordsNeverCarryTheAddress pins, through main, that a
// listener failure after the bind names LISTEN_ADDR and the errno but never the
// address: the line net/http logs while it retries, and the one stage=serve
// record of an accept that fails or of a shutdown whose Close fails.
func TestServeFailureRecordsNeverCarryTheAddress(t *testing.T) {
	sigterm := func(rec map[string]string, child *os.Process) {
		if rec["msg"] == acceptingMsg {
			_ = child.Signal(syscall.SIGTERM)
		}
	}
	for name, tc := range map[string]struct {
		onRecord func(map[string]string, *os.Process)
		retry    string
		reason   string
	}{
		"accept-fails": {
			retry:  "LISTEN_ADDR listener accept failed: " + syscall.EMFILE.Error(),
			reason: "http server exited: LISTEN_ADDR listener accept failed: " + syscall.EPERM.Error(),
		},
		"close-fails": {
			onRecord: sigterm,
			reason:   "http server exited: LISTEN_ADDR listener close failed: " + syscall.EIO.Error(),
		},
	} {
		t.Run(name, func(t *testing.T) {
			setServerEnv(t, map[string]string{"AUTH_PASSWORD": "pw"})
			t.Setenv(mainChildListenerEnv, name)

			stderr, records, code := runMainChild(t, childRun{onRecord: tc.onRecord})

			if code != 1 {
				t.Errorf("exit status = %d, want 1 (stderr %q)", code, stderr)
			}
			if strings.Contains(stderr, addrCredential) {
				t.Errorf("stderr carries the address: %q", stderr)
			}
			var failures int
			for _, rec := range records {
				if rec["msg"] == failedStartMsg {
					failures++
					if rec["level"] != "ERROR" || rec["stage"] != stageServe || rec["error"] != tc.reason {
						t.Errorf("failure record %v, want level ERROR, stage %s and the error %q", rec, stageServe, tc.reason)
					}
				}
			}
			if failures != 1 {
				t.Errorf("stderr = %q, want one %q record", stderr, failedStartMsg)
			}
			if tc.retry != "" && !strings.Contains(stderr, tc.retry) {
				t.Errorf("stderr = %q, want the retried %q", stderr, tc.retry)
			}
		})
	}
}
