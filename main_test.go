package main

import (
	"bufio"
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"testing/synctest"
	"time"

	"github.com/cplieger/go/envx/v3"
	"github.com/cplieger/go/errcode"
	"github.com/cplieger/go/health/v2"
	"github.com/cplieger/go/httpserver/v3"
	"github.com/cplieger/go/masked"
	"github.com/cplieger/go/slogx/capture"
	"github.com/cplieger/web-terminal-engine/v6/terminal"
)

// shutdownManager tears the manager down at the end of a test and fails it
// when the teardown does not finish. It builds its own context rather than
// the test's, since a subtest's context is already cancelled by the time
// cleanups run and a wait against it would report an expiry every time.
// The budget is deliberately generous against the real ceiling (the engine
// bounds a stubborn child's reap at 5s, and the containment and marker
// ladders each spend several grace windows), so a failure here means
// teardown genuinely hung, not that the runner was loaded.
func shutdownManager(t *testing.T, mgr *terminal.SessionManager) {
	t.Helper()
	const budget = 20 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()
	if err := mgr.Shutdown(ctx); err != nil {
		t.Errorf("SessionManager.Shutdown(ctx) = %v, want nil (teardown must finish within %v)", err, budget)
	}
}

// setServerEnv clears every variable this server reads then applies the given
// overrides, so each loadConfig case runs against a known-clean environment
// regardless of the host shell or test ordering. The names are bare rather than
// app-prefixed, which makes an ambient value likelier, so the clear list must
// cover every key loadConfig and setupLogging touch. t.Setenv restores the prior
// values at test end. Each key is unset, not set empty: an empty
// AUTH_PASSWORD_FILE is a refused secret path, not an absent one.
func setServerEnv(t *testing.T, over map[string]string) {
	t.Helper()
	for _, k := range []string{
		"LISTEN_ADDR", "SESSION_CMD", "WORK_DIR", "SCROLLBACK",
		"AUTH_USERNAME", "AUTH_PASSWORD", "AUTH_PASSWORD_FILE", "IDLE_TIMEOUT", "TRUSTED_PROXIES",
		"ALLOWED_HOSTS", "PERSIST_SCROLLBACK", "LOG_LEVEL", "MAX_SESSIONS",
	} {
		t.Setenv(k, "") // registers the restore of the prior value
		if err := os.Unsetenv(k); err != nil {
			t.Fatalf("unset %s: %v", k, err)
		}
	}
	for k, v := range over {
		t.Setenv(k, v)
	}
}

func TestLoadConfigDefaults(t *testing.T) {
	setServerEnv(t, nil)
	cfg, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig() unexpected error: %v", err)
	}
	if cfg.addr != defaultAddr {
		t.Errorf("addr = %q, want %q", cfg.addr, defaultAddr)
	}
	if len(cfg.command) != 1 || cfg.command[0] != defaultCmd {
		t.Errorf("command = %v, want [%q]", cfg.command, defaultCmd)
	}
	// UNSET (nil), not defaulted: with no SCROLLBACK the app holds no opinion
	// and omits the option, so the handler inherits the engine's own default. A
	// number here would be this app re-deciding a sizing question the engine
	// documents, and the three consumers sharing this knob would drift.
	if cfg.scrollback != nil {
		t.Errorf("scrollback = %d, want unset", *cfg.scrollback)
	}
	if cfg.username != "admin" {
		t.Errorf("username = %q, want %q", cfg.username, "admin")
	}
	if !cfg.password.IsZero() {
		t.Error("password is set, want none")
	}
}

func TestLoadConfigCommandSplitting(t *testing.T) {
	setServerEnv(t, map[string]string{"SESSION_CMD": "  /usr/bin/env   bash  -l "})
	cfg, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig() error: %v", err)
	}
	want := []string{"/usr/bin/env", "bash", "-l"}
	if len(cfg.command) != len(want) {
		t.Fatalf("command = %v, want %v", cfg.command, want)
	}
	for i := range want {
		if cfg.command[i] != want[i] {
			t.Errorf("command[%d] = %q, want %q", i, cfg.command[i], want[i])
		}
	}
}

func TestLoadConfigErrors(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
	}{
		{"empty command", map[string]string{"SESSION_CMD": "   "}},
		{"scrollback not an int", map[string]string{"SCROLLBACK": "lots"}},
		{"scrollback negative", map[string]string{"SCROLLBACK": "-5"}},
		{"workdir missing", map[string]string{"WORK_DIR": "/no/such/dir/web-terminal-test"}},
		{"idle reaper negative", map[string]string{"IDLE_TIMEOUT": "-5s"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setServerEnv(t, tt.env)
			if _, err := loadConfig(); err == nil {
				t.Fatalf("loadConfig() = nil error, want error for %s", tt.name)
			}
		})
	}
}

// TestLoadConfigRejectionNamesTheKeyAndNeverTheValue pins the confidentiality
// half of the strict env validators: these errors render into main's ONE
// startup ERROR line, and a compose interpolation mistake can put a
// credential on any variable, so a rejection names the KEY and accepted
// shape only (CWE-532), a parsed out-of-range value included: the same rule
// LOG_LEVEL and envx's BoolStrict follow.
func TestLoadConfigRejectionNamesTheKeyAndNeverTheValue(t *testing.T) {
	// A value shaped like a credential, so a regression prints something obviously wrong.
	const secretish = "not-a-real-credential-AAAAAAAAAAAA"
	tests := []struct {
		name    string
		env     map[string]string
		want    string
		notWant string
	}{
		{"unparseable int names the key only", map[string]string{"SCROLLBACK": "  lots\t"}, "SCROLLBACK must be an integer >= 0", "lots"},
		{"unparseable int never leaks a secret-shaped value", map[string]string{"SCROLLBACK": secretish}, "SCROLLBACK must be an integer >= 0", secretish},
		{"below-min int names the key only", map[string]string{"SCROLLBACK": "-5"}, "SCROLLBACK must be an integer >= 0", "-5"},
		{"unparseable duration names the key only", map[string]string{"IDLE_TIMEOUT": " 5x "}, "IDLE_TIMEOUT must be a non-negative Go duration", "5x"},
		{"unparseable duration never leaks a secret-shaped value", map[string]string{"IDLE_TIMEOUT": secretish}, "IDLE_TIMEOUT must be a non-negative Go duration", secretish},
		{"negative duration names the key only", map[string]string{"IDLE_TIMEOUT": "-5s"}, "IDLE_TIMEOUT must be a non-negative Go duration", "-5"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setServerEnv(t, tt.env)

			_, err := loadConfig()
			if err == nil {
				t.Fatalf("loadConfig() = nil error, want a rejection for %v", tt.env)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %q, want it to contain %q", err, tt.want)
			}
			if tt.notWant != "" && strings.Contains(err.Error(), tt.notWant) {
				t.Errorf("error = %q, must not contain %q: a rejected env value never reaches the log", err, tt.notWant)
			}
		})
	}
}

func TestLoadConfigWorkDirAccepted(t *testing.T) {
	dir := t.TempDir()
	setServerEnv(t, map[string]string{"WORK_DIR": dir})
	cfg, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig() error: %v", err)
	}
	if cfg.workDir != dir {
		t.Errorf("workDir = %q, want %q", cfg.workDir, dir)
	}
}

func TestLoadConfigWorkDirNotDirectory(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "notadir")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	setServerEnv(t, map[string]string{"WORK_DIR": file})
	_, err := loadConfig()
	if err == nil {
		t.Fatal("loadConfig() = nil error, want error when WORK_DIR is a regular file")
	}
	if !strings.Contains(err.Error(), "not a directory") {
		t.Errorf("loadConfig() error = %q, want it to mention %q", err, "not a directory")
	}
}

func TestLoadConfigScrollbackZeroAllowed(t *testing.T) {
	setServerEnv(t, map[string]string{"SCROLLBACK": "0"})
	cfg, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig() error: %v", err)
	}
	// 0 passes through untouched: "retain nothing beyond the live screen" is a
	// coherent request, and it is the one shallow value the engine's clamp does
	// not raise (a client cannot page against a server holding no history, so
	// the inverted outcome the clamp exists to prevent cannot arise).
	if cfg.scrollback == nil || *cfg.scrollback != 0 {
		t.Errorf("scrollback = %v, want 0 set explicitly", cfg.scrollback)
	}
}

// TestLoadConfigScrollbackClampsBelowPagingFloor pins the one adjustment this
// app makes to an operator's number, and pins that it comes from the ENGINE
// rather than from a local copy of the threshold.
//
// A depth between 1 and the paging floor is honoured by the ring but too shallow
// for the server to offer demand-paged history — and the browser's fallback then
// retains its whole legacy buffer, so asking for less server history costs MORE
// phone memory. Clamping up and warning beats obeying that quietly.
func TestLoadConfigScrollbackClampsBelowPagingFloor(t *testing.T) {
	var buf bytes.Buffer
	capture.SwapDefault(t, slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn})))
	shallow := terminal.MinPagingCapacity - 1
	setServerEnv(t, map[string]string{"SCROLLBACK": strconv.Itoa(shallow)})
	cfg, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig() error: %v", err)
	}
	if cfg.scrollback == nil || *cfg.scrollback != terminal.MinPagingCapacity {
		t.Errorf("scrollback = %v, want %d (clamped up to the paging floor)",
			cfg.scrollback, terminal.MinPagingCapacity)
	}
	if log := buf.String(); !strings.Contains(log, "SCROLLBACK") || strings.Contains(log, strconv.Itoa(shallow)) {
		t.Errorf("clamp warning = %q, want it to name SCROLLBACK without the operator's value", log)
	}
}

// TestLoadConfigScrollbackLowersTooDeepValues pins that a depth beyond the engine's
// largest one is lowered to it, with one warning that names the setting alone.
func TestLoadConfigScrollbackLowersTooDeepValues(t *testing.T) {
	var buf bytes.Buffer
	capture.SwapDefault(t, slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn})))
	setServerEnv(t, map[string]string{"SCROLLBACK": "50000000", "ALLOWED_HOSTS": "localhost"})
	cfg, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig() error: %v", err)
	}
	if cfg.scrollback == nil || *cfg.scrollback != 1_000_000 {
		t.Errorf("scrollback = %v, want a million", cfg.scrollback)
	}
	if log := buf.String(); !strings.Contains(log, "SCROLLBACK is above the largest depth") || strings.Contains(log, "50000000") {
		t.Errorf("warning = %q, want it to name SCROLLBACK without the operator's value", log)
	}
}

// TestWarnIfExposed asserts the warn decision (warn vs. stay silent) across
// every LISTEN_ADDR form by capturing slog.Default() into a buffer: loopback
// (v4/v6/name) and password-set cases must stay silent, while wildcard,
// routable, and unparseable hosts without a password must warn. warnIfExposed
// is the only guardrail against an accidental open shell, so this log-only
// security contract is pinned here. Cases run serially (no t.Parallel) because
// they swap the process-global default logger.
func TestWarnIfExposed(t *testing.T) {
	cases := []struct {
		name     string
		addr     string
		pass     string
		wantWarn bool
	}{
		{"password set on exposed addr", "0.0.0.0:7681", "pw", false},
		{"loopback ipv4", "127.0.0.1:7681", "", false},
		{"loopback name", "localhost:7681", "", false},
		// Case-variant loopback stays silent (2026-07 fix, approved behavior
		// change): the old case-sensitive match spuriously warned on
		// "Localhost"; httpserver.ClassifyBind folds like the sibling apps.
		{"loopback name mixed case", "Localhost:7681", "", false},
		{"loopback ipv6", "[::1]:7681", "", false},
		// The classify-the-unsplit-input recipe: a portless loopback LISTEN_ADDR
		// is read as a bare host and stays silent, exactly as before the
		// httpserver migration (it fails at Listen with its own error).
		{"portless loopback stays silent", "127.0.0.1", "", false},
		{"wildcard ipv4 no auth", "0.0.0.0:7681", "", true},
		{"wildcard ipv6 no auth", "[::]:7681", "", true},
		{"routable ip no auth", "192.168.1.10:7681", "", true},
		{"unparseable addr no auth", "garbage", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			capture.SwapDefault(t, slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn, ReplaceAttr: dropTime})))

			warnIfExposed(tc.addr, masked.NewSecret(tc.pass))

			gotWarn := buf.Len() > 0
			if gotWarn != tc.wantWarn {
				t.Errorf("warnIfExposed(addr=%q, passwordSet=%t) warned=%v, want %v (log=%q)",
					tc.addr, tc.pass != "", gotWarn, tc.wantWarn, buf.String())
			}
			for _, part := range addrParts(tc.addr) {
				if strings.Contains(buf.String(), part) {
					t.Errorf("warning = %q carries %q from the LISTEN_ADDR value", buf.String(), part)
				}
			}
			if tc.wantWarn && !strings.Contains(buf.String(), "LISTEN_ADDR") {
				t.Errorf("warning = %q, want it to name LISTEN_ADDR", buf.String())
			}
		})
	}
}

// addrParts returns the host and the port of addr, or addr whole when it has
// no port, so an absence check catches a message that logs either.
func addrParts(addr string) []string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return []string{addr}
	}
	return slices.DeleteFunc([]string{host, port}, func(s string) bool { return s == "" })
}

// dropTime removes a record's timestamp, whose digits could match a port.
func dropTime(groups []string, a slog.Attr) slog.Attr {
	if len(groups) == 0 && a.Key == slog.TimeKey {
		return slog.Attr{}
	}
	return a
}

// basicAuthRequest drives a request through basicAuth with the given
// credentials and returns the response recorder. A nil creds pair sends no
// Authorization header.
func basicAuthRequest(user, pass string, creds *[2]string) *httptest.ResponseRecorder {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("inner"))
	})
	gate, err := newBasicAuthGate(user, masked.NewSecret(pass), nil)
	if err != nil {
		panic(err)
	}
	h := gate.middleware(next)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if creds != nil {
		req.SetBasicAuth(creds[0], creds[1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// TestSessionDoesNotInheritThePassword asks a program that a real session runs
// which variables it got, after the server took its configuration. The program
// reports names only, so a failure prints no value.
func TestSessionDoesNotInheritThePassword(t *testing.T) {
	dir := t.TempDir()
	const script = `for name in AUTH_PASSWORD AUTH_PASSWORD_FILE AUTH_PASSWORD_HINT OPERATORS_OWN; do
  if printenv "$name" >/dev/null; then echo "$name"; fi
done >names.part
mv names.part names
`
	for name, content := range map[string]string{"report.sh": script, "password": "test-password\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	setServerEnv(t, map[string]string{
		"SESSION_CMD":        "/bin/sh report.sh",
		"WORK_DIR":           dir,
		"AUTH_PASSWORD":      "not-used-beside-a-file",
		"AUTH_PASSWORD_FILE": filepath.Join(dir, "password"),
	})
	t.Setenv("AUTH_PASSWORD_HINT", "stays")
	t.Setenv("OPERATORS_OWN", "stays")

	cfg, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig() error: %v", err)
	}
	if cfg.password.Reveal() != "test-password" {
		t.Fatal("the server did not take the password from its file")
	}
	mgr := terminal.NewSessionManager(sessionFactory(&cfg))
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = mgr.Shutdown(ctx)
	})
	if _, err := mgr.Create(); err != nil {
		t.Fatalf("Create() error: %v", err)
	}

	var names []byte
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if names, err = os.ReadFile(filepath.Join(dir, "names")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the session reported nothing: %v", err)
		}
	}
	if got, want := strings.Fields(string(names)), []string{"AUTH_PASSWORD_HINT", "OPERATORS_OWN"}; !slices.Equal(got, want) {
		t.Errorf("the session inherits %v, want %v", got, want)
	}
}

func TestBasicAuth(t *testing.T) {
	const user, pass = "admin", "s3cret"

	t.Run("correct credentials pass through", func(t *testing.T) {
		rec := basicAuthRequest(user, pass, &[2]string{user, pass})
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if rec.Body.String() != "inner" {
			t.Errorf("body = %q, want %q", rec.Body.String(), "inner")
		}
	})

	t.Run("no credentials -> 401 envelope with challenge", func(t *testing.T) {
		rec := basicAuthRequest(user, pass, nil)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
		if got := rec.Header().Get("WWW-Authenticate"); got != `Basic realm="web-terminal", charset="UTF-8"` {
			t.Errorf("WWW-Authenticate = %q, want the Basic challenge a browser shows", got)
		}
		var envelope httpserver.ErrorResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
			t.Fatalf("401 body is not a httpserver.ErrorResponse: %v (body: %s)", err, rec.Body.String())
		}
		if envelope.Code != "unauthorized" {
			t.Errorf("refusal code = %q, want %q", envelope.Code, "unauthorized")
		}
	})

	t.Run("wrong password -> 401", func(t *testing.T) {
		rec := basicAuthRequest(user, pass, &[2]string{user, "wrong"})
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("wrong username -> 401", func(t *testing.T) {
		rec := basicAuthRequest(user, pass, &[2]string{"root", pass})
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want 401", rec.Code)
		}
	})

	// The empty-configured cases pin the httpserver verifier's fail-CLOSED
	// contract at the app level: an empty configured secret matches nothing,
	// not everything — even a client presenting the same empty string gets
	// 401. Production wiring never configures an empty pair (newHandler skips
	// the middleware entirely when no password is set, and envx.String
	// defaults an empty AUTH_USERNAME to "admin"), so an open endpoint is only
	// ever the explicit skip, never an accidental empty-secret match.
	t.Run("empty configured password fails closed", func(t *testing.T) {
		rec := basicAuthRequest(user, "", &[2]string{user, ""})
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("empty configured username fails closed", func(t *testing.T) {
		rec := basicAuthRequest("", pass, &[2]string{"", pass})
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want 401", rec.Code)
		}
	})
}

// cspDirective returns the single CSP directive named `name` (e.g.
// "script-src") from a policy string, failing the test if it is absent.
func cspDirective(t *testing.T, csp, name string) string {
	t.Helper()
	for d := range strings.SplitSeq(csp, ";") {
		d = strings.TrimSpace(d)
		if d == name || strings.HasPrefix(d, name+" ") {
			return d
		}
	}
	t.Fatalf("CSP %q has no %q directive", csp, name)
	return ""
}

// hashToken computes the CSP 'sha256-<std-base64>' source token for content,
// mirroring what a browser hashes for an inline script. It derives the value
// from the input (never a hardcoded literal) so the tests track index.html.
func hashToken(content string) string {
	sum := sha256.Sum256([]byte(content))
	return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
}

// TestSecurityHeadersSetsCSPAndNosniff drives the fully assembled handler and
// asserts a response carries nosniff and the hash-pinned CSP — i.e. that
// httpserver.SecurityHeaders is wired into the Chain with the app's WithCSP policy.
func TestSecurityHeadersSetsCSPAndNosniff(t *testing.T) {
	var ready health.Status
	ready.Set(true)
	h := newTestHandler(t, config{}, &ready, nil)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q, want %q", got, "nosniff")
	}
	csp := rec.Header().Get("Content-Security-Policy")

	// script-src is hardened: 'self' plus at least one pinned sha256 hash, and
	// NO 'unsafe-inline'.
	scriptSrc := cspDirective(t, csp, "script-src")
	if !strings.Contains(scriptSrc, "'self'") {
		t.Errorf("script-src = %q, want it to contain 'self'", scriptSrc)
	}
	if !strings.Contains(scriptSrc, "'sha256-") {
		t.Errorf("script-src = %q, want it to pin at least one 'sha256-...' hash", scriptSrc)
	}
	if strings.Contains(scriptSrc, "'unsafe-inline'") {
		t.Errorf("script-src = %q, want 'unsafe-inline' dropped", scriptSrc)
	}

	// style-src is hash-pinned, not 'unsafe-inline': the renderer styles via
	// CSSOM property setters, which style-src does not govern, and neither
	// the UI nor the engine template emits a style= attribute, so nothing
	// here depends on inline-style relaxation.
	styleSrc := cspDirective(t, csp, "style-src")
	if strings.Contains(styleSrc, "'unsafe-inline'") {
		t.Errorf("style-src = %q, want 'unsafe-inline' dropped in favour of a hash", styleSrc)
	}
	if !strings.Contains(styleSrc, "'sha256-") {
		t.Errorf("style-src = %q, want an inline-style sha256 hash", styleSrc)
	}

	// Every other directive is unchanged.
	for _, want := range []string{
		"default-src 'self'", "img-src 'self' data:", "font-src 'self'",
		"connect-src 'self'", "frame-ancestors 'none'", "base-uri 'none'",
		"object-src 'none'", "form-action 'none'",
	} {
		if !strings.Contains(csp, want) {
			t.Errorf("CSP = %q, want it to contain %q", csp, want)
		}
	}
}

// TestCSPScriptHashesMatchEmbeddedInlineScripts is the anti-drift guard for
// script-src: a regexp oracle (independent of the production byte scanner)
// re-extracts every inline <script> in the embedded index.html, asserts the one
// it finds is the importmap, and asserts script-src pins exactly its hash.
func TestCSPScriptHashesMatchEmbeddedInlineScripts(t *testing.T) {
	indexHTML, err := staticFS.ReadFile("static/index.html")
	if err != nil {
		t.Fatalf("read embedded static/index.html: %v", err)
	}

	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		t.Fatalf("fs.Sub: %v", err)
	}
	// The CSP the app actually sends is built by buildCSPPolicy from the embedded
	// index.html; assert directly against that (the anti-drift subject) rather
	// than round-tripping it through the security-headers middleware.
	csp, err := buildCSPPolicy(sub)
	if err != nil {
		t.Fatalf("buildCSPPolicy: %v", err)
	}

	// Independent oracle: a regexp extractor, structurally different from the
	// production scanner. `(?is)` makes `.` span newlines and matching
	// case-insensitive; `.*?` stops at the first closing tag.
	scriptRE := regexp.MustCompile(`(?is)<script\b([^>]*)>(.*?)</script\s*>`)
	srcRE := regexp.MustCompile(`(?i)(^|[\s/])src\s*=`)
	importmapRE := regexp.MustCompile(`(?i)(^|\s)type\s*=\s*"importmap"`)

	found := 0
	for _, m := range scriptRE.FindAllSubmatch(indexHTML, -1) {
		if srcRE.Match(m[1]) {
			continue // external script, allowed by 'self'
		}
		found++
		if !importmapRE.Match(m[1]) {
			t.Errorf("inline <script%s> is not the importmap; the page's boot code belongs in an external module", m[1])
		}
		token := hashToken(string(m[2]))
		// Exact, so a stale or extra hash admitting a removed script fails too.
		if want, got := "script-src 'self' "+token, cspDirective(t, csp, "script-src"); got != want {
			t.Errorf("script-src = %q, want %q\ncontent=%q", got, want, m[2])
		}
	}
	if found != 1 {
		t.Fatalf("oracle found %d inline scripts in index.html, want exactly 1 (the importmap); the regexp or the file changed", found)
	}
}

// TestPageScriptsAreEmbedded pins that every external script index.html loads
// ships in the embedded tree, or the page boots to a 404 behind the loading
// overlay.
func TestPageScriptsAreEmbedded(t *testing.T) {
	t.Parallel()
	indexHTML, err := staticFS.ReadFile("static/index.html")
	if err != nil {
		t.Fatalf("read embedded static/index.html: %v", err)
	}
	srcs := regexp.MustCompile(`(?i)<script\b[^>]*\ssrc="/([^"]+)"`).FindAllSubmatch(indexHTML, -1)
	if len(srcs) == 0 {
		t.Fatal("index.html loads no external script; the boot module is missing")
	}
	for _, m := range srcs {
		if body, err := staticFS.ReadFile("static/" + string(m[1])); err != nil || len(body) == 0 {
			t.Errorf("index.html loads /%s, which is not embedded (err=%v)", m[1], err)
		}
	}
}

// TestBootModuleImportsAreMapped pins that every bare specifier static/app.js
// imports has a key in the page's importmap: the browser resolves bare
// specifiers only through that map, so an unmapped one aborts module loading
// and leaves the loading overlay spinning.
func TestBootModuleImportsAreMapped(t *testing.T) {
	t.Parallel()
	indexHTML, err := staticFS.ReadFile("static/index.html")
	if err != nil {
		t.Fatalf("read embedded static/index.html: %v", err)
	}
	appJS, err := staticFS.ReadFile("static/app.js")
	if err != nil {
		t.Fatalf("read embedded static/app.js: %v", err)
	}
	m := regexp.MustCompile(`(?s)<script type="importmap">(.*?)</script>`).FindSubmatch(indexHTML)
	if m == nil {
		t.Fatal("index.html has no importmap")
	}
	var importmap struct {
		Imports map[string]string `json:"imports"`
	}
	if err := json.Unmarshal(m[1], &importmap); err != nil {
		t.Fatalf("importmap is not valid JSON: %v", err)
	}
	specs := regexp.MustCompile(`\bfrom\s+"([^"./][^"]*)"`).FindAllSubmatch(appJS, -1)
	if len(specs) == 0 {
		t.Fatal("found no bare import in app.js; the extraction is broken")
	}
	for _, s := range specs {
		if _, ok := importmap.Imports[string(s[1])]; !ok {
			t.Errorf("app.js imports %q, which the importmap does not map", s[1])
		}
	}
}

// fallbackCSPPolicy assembles the CSP with BOTH hash slots relaxed to
// 'unsafe-inline' instead of pinned hashes. It lives in the TEST file by
// design: production always goes through buildCSPPolicy against the real
// embedded index.html and never relaxes script-src or style-src, so a relaxed
// builder must not be reachable from (or even compiled into) the production
// binary. Tests that do not exercise the inline scripts use it as their policy
// stand-in.
func fallbackCSPPolicy() string {
	return fmt.Sprintf(cspTemplate, "'unsafe-inline'", "'unsafe-inline'")
}

// TestFallbackCSPPolicy exercises the test-only helper above: it relaxes both
// script-src and style-src to 'unsafe-inline' (no pinned hashes) while keeping
// the other directives.
func TestFallbackCSPPolicy(t *testing.T) {
	policy := fallbackCSPPolicy()
	scriptSrc := cspDirective(t, policy, "script-src")
	if !strings.Contains(scriptSrc, "'unsafe-inline'") {
		t.Errorf("fallback script-src = %q, want it to contain 'unsafe-inline' (test-only relaxation)", scriptSrc)
	}
	if strings.Contains(scriptSrc, "'sha256-") {
		t.Errorf("fallback script-src = %q, want no pinned sha256 hash", scriptSrc)
	}
	// style-src is relaxed here for the same test-only reason. Production pins a
	// hash; TestCSPHeaderIsPresent asserts that on the real policy.
	styleSrc := cspDirective(t, policy, "style-src")
	if !strings.Contains(styleSrc, "'unsafe-inline'") {
		t.Errorf("fallback style-src = %q, want the test-only 'unsafe-inline' relaxation", styleSrc)
	}
	if strings.Contains(styleSrc, "'sha256-") {
		t.Errorf("fallback style-src = %q, want no pinned sha256 hash", styleSrc)
	}
}

// TestBuildCSPPolicyFailsLoud pins that a malformed build aborts startup: an
// error, never a degraded policy, when index.html is missing or does not hold
// exactly one inline <script> (the importmap) and exactly one inline <style>.
func TestBuildCSPPolicyFailsLoud(t *testing.T) {
	cases := []struct {
		name string
		fsys fs.FS
	}{
		{"missing index.html", fstest.MapFS{}},
		{"only external scripts", fstest.MapFS{
			"index.html": &fstest.MapFile{Data: []byte(`<html><style>a{}</style><body><script src="/vendor/x.js"></script></body></html>`)},
		}},
		{"two inline scripts", fstest.MapFS{
			"index.html": &fstest.MapFile{Data: []byte(`<html><style>a{}</style><script type="importmap">{}</script><script type="module">boot()</script></html>`)},
		}},
		// The style half, mirroring web-terminal-kiro's cases: anything other
		// than exactly one inline block must abort rather than degrade.
		{"no style block", fstest.MapFS{
			"index.html": &fstest.MapFile{Data: []byte(`<html><script type="importmap">{}</script></html>`)},
		}},
		{"unterminated style open tag", fstest.MapFS{
			"index.html": &fstest.MapFile{Data: []byte(`<html><script type="importmap">{}</script><style`)},
		}},
		{"two style blocks", fstest.MapFS{
			"index.html": &fstest.MapFile{Data: []byte(`<html><script type="importmap">{}</script><style>a{}</style><style>b{}</style>`)},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := buildCSPPolicy(tc.fsys); err == nil {
				t.Errorf("buildCSPPolicy(%s) = nil error, want a fail-loud error", tc.name)
			}
		})
	}
}

// fakeHijacker is a ResponseWriter that implements http.Hijacker so a test can
// assert the hijack call reaches the underlying writer through the middleware
// chain's httpserver.Logging StatusRecorder wrapper (the path the /ws WebSocket
// upgrade depends on).
type fakeHijacker struct {
	http.ResponseWriter
	hijacked bool
}

func (f *fakeHijacker) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	f.hijacked = true
	return nil, nil, errors.New("test hijacker: no real connection")
}

// TestWebSocketHijackReachesThroughChain drives GET /ws through the fully
// assembled newHandler middleware chain (httpserver.Logging -> Recoverer -> Gzip ->
// ... -> mux) with an underlying
// ResponseWriter that implements http.Hijacker, and asserts the hijack is
// actually reached via http.ResponseController. httpserver.Logging wraps the writer
// in a StatusRecorder, so this pins that the recorder stays transparent to the
// hijack the /ws WebSocket upgrade needs, through the real production chain.
func TestWebSocketHijackReachesThroughChain(t *testing.T) {
	var ready health.Status
	ready.Set(true)
	var reached bool
	ws := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reached = true
		_, _, _ = http.NewResponseController(w).Hijack()
	})
	h, err := newHandler(&config{}, terminal.SessionHandlers{WS: ws, REST: stubHandler{}, Events: stubHandler{}}, &ready)
	if err != nil {
		t.Fatalf("newHandler() error: %v", err)
	}

	fh := &fakeHijacker{ResponseWriter: httptest.NewRecorder()}
	req := httptest.NewRequest(http.MethodGet, "/ws", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	h.ServeHTTP(fh, req)

	if !reached {
		t.Fatal("handler never ran")
	}
	if !fh.hijacked {
		t.Error("Hijack did not reach the underlying ResponseWriter through the middleware chain; the /ws WebSocket upgrade would break")
	}
}

// stubHandler is a stand-in for the engine's terminal handler so route tests
// don't need a real PTY.
type stubHandler struct{ hit *atomic.Bool }

func (s stubHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	if s.hit != nil {
		s.hit.Store(true)
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ws-stub"))
}

// newTestHandler builds the real handler with stub session handlers. It fails
// the test if the embedded static assets can't be opened. Only the WS hit flag
// is wired here (the routes most tests care about); the session-route tests
// below call newHandler directly with their own hit-tracking stubs.
func newTestHandler(t *testing.T, cfg config, ready health.Signal, wsHit *atomic.Bool) http.Handler {
	t.Helper()
	h, err := newHandler(&cfg, terminal.SessionHandlers{WS: stubHandler{hit: wsHit}, REST: stubHandler{}, Events: stubHandler{}}, ready)
	if err != nil {
		t.Fatalf("newHandler() error: %v", err)
	}
	return h
}

// TestHealthzBody pins the health body every cplieger app answers with: the
// verdict is the code, the body names each standing fault, and no cache may keep it.
func TestHealthzBody(t *testing.T) {
	for _, tc := range []struct {
		name    string
		serving bool
		code    int
		body    string
	}{
		{name: "serving", serving: true, code: http.StatusOK, body: `{"status":"ok"}` + "\n"},
		{
			name: "starting or draining", serving: false, code: http.StatusServiceUnavailable,
			body: `{"status":"unhealthy","reasons":["starting up or shutting down"]}` + "\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ready health.Status
			ready.Set(tc.serving)
			h := newTestHandler(t, config{}, &ready, nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, healthzPath, nil))
			if rec.Code != tc.code {
				t.Errorf("GET /healthz = %d, want %d", rec.Code, tc.code)
			}
			if got := rec.Body.String(); got != tc.body {
				t.Errorf("GET /healthz body = %q, want %q", got, tc.body)
			}
			for header, want := range map[string]string{
				"Content-Type":           "application/json",
				"Cache-Control":          "no-store",
				"X-Content-Type-Options": "nosniff",
			} {
				if got := rec.Header().Get(header); got != want {
					t.Errorf("GET /healthz %s = %q, want %q", header, got, want)
				}
			}
		})
	}
}

// TestHealthzMethods pins GET and HEAD as the only methods /healthz answers. The
// static mount at "/" matches every method, so without its own 405 a POST would
// reach the file server instead.
func TestHealthzMethods(t *testing.T) {
	for _, tc := range []struct {
		name    string
		serving bool
		head    int
	}{
		{name: "serving", serving: true, head: http.StatusOK},
		{name: "starting or draining", serving: false, head: http.StatusServiceUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ready health.Status
			ready.Set(tc.serving)
			h := newTestHandler(t, config{}, &ready, nil)

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodHead, healthzPath, nil))
			if rec.Code != tc.head {
				t.Errorf("HEAD /healthz = %d, want %d", rec.Code, tc.head)
			}

			for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, pageRequest(method, healthzPath, nil))
				if rec.Code != http.StatusMethodNotAllowed {
					t.Errorf("%s /healthz = %d, want 405", method, rec.Code)
				}
				if allow := rec.Header().Get("Allow"); allow != "GET, HEAD" {
					t.Errorf("%s /healthz Allow = %q, want %q", method, allow, "GET, HEAD")
				}
				if body := rec.Body.String(); strings.Contains(body, `"status"`) {
					t.Errorf("%s /healthz body = %q, want no health verdict", method, body)
				}
			}
		})
	}
}

// TestHealthzNeedsNoLogin pins /healthz as the one route AUTH_PASSWORD leaves open,
// so an uptime prober needs no credential, and a prober that still sends one keeps
// working. Every other route, and every other spelling of this one, still asks.
func TestHealthzNeedsNoLogin(t *testing.T) {
	cfg := config{username: "admin", password: masked.NewSecret("pw")}
	get := func(h http.Handler, method, path string, creds *[2]string) *httptest.ResponseRecorder {
		req := pageRequest(method, path, nil)
		if creds != nil {
			req.SetBasicAuth(creds[0], creds[1])
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	t.Run("answers with and without credentials", func(t *testing.T) {
		var ready health.Status
		ready.Set(true)
		h := newTestHandler(t, cfg, &ready, nil)
		for name, creds := range map[string]*[2]string{
			"none":  nil,
			"valid": {"admin", "pw"},
			"wrong": {"admin", "wrong"},
		} {
			for _, method := range []string{http.MethodGet, http.MethodHead} {
				if code := get(h, method, healthzPath, creds).Code; code != http.StatusOK {
					t.Errorf("%s /healthz with %s credentials = %d, want 200", method, name, code)
				}
			}
		}
	})

	t.Run("reports a drain without credentials", func(t *testing.T) {
		var ready health.Status
		h := newTestHandler(t, cfg, &ready, nil)
		if code := get(h, http.MethodGet, healthzPath, nil).Code; code != http.StatusServiceUnavailable {
			t.Errorf("GET /healthz while not serving = %d, want 503", code)
		}
	})

	t.Run("other methods are 405 without credentials", func(t *testing.T) {
		var ready health.Status
		ready.Set(true)
		h := newTestHandler(t, cfg, &ready, nil)
		if code := get(h, http.MethodPost, healthzPath, nil).Code; code != http.StatusMethodNotAllowed {
			t.Errorf("POST /healthz = %d, want 405", code)
		}
	})

	t.Run("every other route still asks", func(t *testing.T) {
		var ready health.Status
		ready.Set(true)
		h := newTestHandler(t, cfg, &ready, nil)
		for _, path := range []string{
			"/", "/index.html", "/style.css", "/ws", "/ws?session=abc",
			terminal.SessionsPath, terminal.SessionsPath + "/events", terminal.SessionsPath + "/abc",
			"/healthz/", "/healthz/x",
		} {
			rec := get(h, http.MethodGet, path, nil)
			if rec.Code != http.StatusUnauthorized {
				t.Errorf("unauthenticated GET %s = %d, want 401", path, rec.Code)
			}
			if rec.Header().Get("WWW-Authenticate") == "" {
				t.Errorf("unauthenticated GET %s carries no Basic challenge", path)
			}
		}
		if code := get(h, http.MethodPost, terminal.SessionsPath, nil).Code; code != http.StatusUnauthorized {
			t.Errorf("unauthenticated POST %s = %d, want 401", terminal.SessionsPath, code)
		}
		if code := get(h, http.MethodGet, "/", &[2]string{"admin", "pw"}).Code; code != http.StatusOK {
			t.Errorf("authenticated GET / = %d, want 200", code)
		}
	})

	t.Run("probes spend no failed-login token", func(t *testing.T) {
		var ready health.Status
		ready.Set(true)
		h := newTestHandler(t, cfg, &ready, nil)
		for i := range failedAuthBurst * 3 {
			if code := get(h, http.MethodGet, healthzPath, &[2]string{"admin", "wrong"}).Code; code != http.StatusOK {
				t.Fatalf("probe %d = %d, want 200", i+1, code)
			}
		}
		if code := get(h, http.MethodGet, "/", &[2]string{"admin", "wrong"}).Code; code != http.StatusUnauthorized {
			t.Errorf("first failed login after %d probes = %d, want 401 (a probe must not drain the operator's bucket)",
				failedAuthBurst*3, code)
		}
	})

	t.Run("the host allowlist still applies", func(t *testing.T) {
		var ready health.Status
		ready.Set(true)
		h := newTestHandler(t, config{username: "admin", password: masked.NewSecret("pw"), hostPolicy: hostPolicyFor(t, "term.example.com")}, &ready, nil)
		for host, want := range map[string]int{"attacker.evil:7681": http.StatusForbidden, "term.example.com:7681": http.StatusOK} {
			req := httptest.NewRequest(http.MethodGet, "http://"+host+healthzPath, nil)
			req.RemoteAddr = "192.168.1.50:44444"
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != want {
				t.Errorf("GET /healthz with Host %s = %d, want %d", host, rec.Code, want)
			}
		}
	})
}

func TestRouteWSReachesTerminal(t *testing.T) {
	var ready health.Status
	var wsHit atomic.Bool
	ready.Set(true)
	h := newTestHandler(t, config{}, &ready, &wsHit)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ws", nil))
	if !wsHit.Load() {
		t.Error("/ws did not reach the terminal handler")
	}
	if rec.Body.String() != "ws-stub" {
		t.Errorf("/ws body = %q, want %q", rec.Body.String(), "ws-stub")
	}
}

// TestLoadConfigMaxSessions pins MAX_SESSIONS as docs/configuration.md states it: 50
// when unset, a number as given, 0 for no limit, and no start with anything else.
func TestLoadConfigMaxSessions(t *testing.T) {
	for value, want := range map[string]int{"": 50, "3": 3, "0": 0} {
		setServerEnv(t, map[string]string{"MAX_SESSIONS": value})
		cfg, err := loadConfig()
		if err != nil {
			t.Fatalf("loadConfig() with MAX_SESSIONS=%q: %v", value, err)
		}
		if cfg.maxSessions != want {
			t.Errorf("MAX_SESSIONS=%q gives %d, want %d", value, cfg.maxSessions, want)
		}
	}
	for _, value := range []string{"-1", "many", "1.5"} {
		setServerEnv(t, map[string]string{"MAX_SESSIONS": value})
		if _, err := loadConfig(); err == nil || !strings.Contains(err.Error(), "MAX_SESSIONS") {
			t.Errorf("loadConfig() with MAX_SESSIONS=%q = %v, want an error naming MAX_SESSIONS", value, err)
		}
	}
}

func TestLoadConfigIdleReaper(t *testing.T) {
	t.Run("idle reaper duration parsed and validated", func(t *testing.T) {
		setServerEnv(t, map[string]string{"IDLE_TIMEOUT": "30m"})
		cfg, err := loadConfig()
		if err != nil {
			t.Fatalf("loadConfig() error: %v", err)
		}
		if cfg.idleReaper != 30*time.Minute {
			t.Errorf("idleReaper = %v, want 30m", cfg.idleReaper)
		}
		setServerEnv(t, map[string]string{"IDLE_TIMEOUT": "nonsense"})
		if _, err := loadConfig(); err == nil {
			t.Error("loadConfig() with IDLE_TIMEOUT=nonsense = nil error, want error")
		}
	})
}

// trustedContains reports whether ip is inside any of the parsed trusted prefixes.
func trustedContains(prefixes []netip.Prefix, ip string) bool {
	parsed := netip.MustParseAddr(ip)
	for _, p := range prefixes {
		if p.Contains(parsed) {
			return true
		}
	}
	return false
}

// trusting is a fixed trusted-proxy set, for a handler test.
func trusting(entries ...string) proxies {
	return func() []netip.Prefix {
		out := make([]netip.Prefix, len(entries))
		for i, e := range entries {
			out[i] = netip.MustParsePrefix(e)
		}
		return out
	}
}

// TestWatchTrustedProxies pins TRUSTED_PROXIES as docs/configuration.md states it:
// unset trusts nobody, so the socket peer is the client; an entry is an address or
// a network; a refused entry counts for nothing while the others stay trusted, and
// the warning names one-based positions, never the text. Serial: the cases mutate
// the process-global default logger and env.
func TestWatchTrustedProxies(t *testing.T) {
	for name, value := range map[string]string{"unset": "", "blank": "  ,  , "} {
		t.Run(name+" trusts nobody", func(t *testing.T) {
			t.Setenv("TRUSTED_PROXIES", value)
			if got := watchTrustedProxies(t.Context()); got != nil {
				t.Errorf("trusted proxies = %v, want none and no watch", got.live())
			}
		})
	}

	t.Run("addresses and networks are trusted", func(t *testing.T) {
		t.Setenv("TRUSTED_PROXIES", "192.0.2.10/32, 192.168.1.5 , ::1, 198.51.100.0/24")
		live := watchTrustedProxies(t.Context()).live()
		for _, c := range []struct {
			ip   string
			want bool
		}{
			{"192.0.2.10", true},
			{"192.0.2.11", false}, // a /32 trusts its one address only
			{"192.168.1.5", true},
			{"192.168.1.6", false}, // nor its neighbor
			{"::1", true},
			{"198.51.100.1", true},
			{"198.51.100.254", true},
			{"198.51.101.1", false}, // outside the network
		} {
			if got := trustedContains(live, c.ip); got != c.want {
				t.Errorf("trusted proxies contain %s = %v, want %v", c.ip, got, c.want)
			}
		}
	})

	for name, tc := range map[string]struct {
		value, positions string
		hidden           []string
	}{
		"a network that names everybody": {
			value: "192.0.2.10, ::/64", positions: "positions=[2]", hidden: []string{"::/64"},
		},
		"malformed entries": {
			value: "192.0.2.10, not-an-ip, 999.999.999.999", positions: `positions="[2 3]"`, hidden: []string{"not-an-ip", "999.999.999.999"},
		},
	} {
		t.Run(name+" is refused by position and the others stay trusted", func(t *testing.T) {
			var buf bytes.Buffer
			capture.SwapDefault(t, slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn})))

			t.Setenv("TRUSTED_PROXIES", tc.value)
			live := watchTrustedProxies(t.Context()).live()
			if len(live) != 1 || !trustedContains(live, "192.0.2.10") {
				t.Errorf("trusted proxies = %v, want 192.0.2.10 alone", live)
			}
			// The values never reach the log: a mis-expanded variable could put a
			// credential in one (CWE-532).
			log := buf.String()
			if !strings.Contains(log, "TRUSTED_PROXIES") || !strings.Contains(log, tc.positions) {
				t.Errorf("warn log %q, want it to name TRUSTED_PROXIES and %s", log, tc.positions)
			}
			for _, bad := range tc.hidden {
				if strings.Contains(log, bad) {
					t.Errorf("warn log %q names the rejected entry %q; refused values must never be logged", log, bad)
				}
			}
		})
	}
}

// TestLoadConfigAllowedHosts pins ALLOWED_HOSTS as docs/configuration.md "Host
// names" and httpserver's ParseHostSetting docs state it: unset answers only
// loopback, with a warning that says so; a valid list is an exact-match gate; a
// refused entry is dropped and named in one Warn line by its position, counted
// from 1 with blank entries counted, never by its text, while the server keeps
// serving the rest; an all-refused list admits only loopback. Serial: mutates
// the process-global default logger and env.
func TestLoadConfigAllowedHosts(t *testing.T) {
	allows := func(t *testing.T, policy *httpserver.HostPolicy, host, remoteAddr string) bool {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "http://"+host+"/probe", nil)
		if remoteAddr != "" {
			req.RemoteAddr = remoteAddr
		}
		return policy.Allows(req)
	}

	t.Run("unset answers only loopback", func(t *testing.T) {
		var buf bytes.Buffer
		capture.SwapDefault(t, slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn})))

		setServerEnv(t, nil)
		cfg, err := loadConfig()
		if err != nil {
			t.Fatalf("loadConfig() error: %v", err)
		}
		var ready health.Status
		ready.Set(true)
		h := newTestHandler(t, cfg, &ready, nil)
		for _, c := range []struct {
			name, host, remote string
			want               int
		}{
			{"a LAN read", "192.168.1.5:7681", "192.168.1.50:44444", http.StatusForbidden},
			{"a name read", "term.example.com:7681", "192.168.1.50:44444", http.StatusForbidden},
			{"a remote peer naming localhost", "localhost:7681", "192.168.1.50:44444", http.StatusForbidden},
			{"a loopback read", "localhost:7681", "127.0.0.1:54321", http.StatusOK},
		} {
			req := httptest.NewRequest(http.MethodGet, "http://"+c.host+"/", nil)
			req.RemoteAddr = c.remote
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != c.want {
				t.Errorf("%s: GET / on Host %s = %d, want %d", c.name, c.host, rec.Code, c.want)
			}
		}
		if log := buf.String(); !strings.Contains(log, "ALLOWED_HOSTS is unset or blank") || !strings.Contains(log, "every host is refused") || !strings.Contains(log, "except over loopback") || !strings.Contains(log, "until it is listed") {
			t.Errorf("warn log %q, want it to say every host is refused until it is listed, except over loopback", log)
		}
	})

	t.Run("valid list canonicalizes into an exact-match gate", func(t *testing.T) {
		setServerEnv(t, map[string]string{"ALLOWED_HOSTS": "localhost, 192.168.1.5, Term.Example.COM."})
		cfg, err := loadConfig()
		if err != nil {
			t.Fatalf("loadConfig() error: %v", err)
		}
		if !cfg.hostPolicy.Active() || cfg.hostPolicy.Size() != 3 {
			t.Fatalf("hostPolicy active=%v size=%d, want active with 3 entries", cfg.hostPolicy.Active(), cfg.hostPolicy.Size())
		}
		for _, c := range []struct {
			host string
			want bool
		}{
			{"localhost:7681", true},
			{"192.168.1.5:7681", true},
			{"TERM.example.com:1234", true}, // case + port canonicalize
			{"attacker.evil:7681", false},
		} {
			if got := allows(t, cfg.hostPolicy, c.host, "192.168.1.50:44444"); got != c.want {
				t.Errorf("Allows(Host %q) = %v, want %v", c.host, got, c.want)
			}
		}
	})

	warnLines := func(log string) []string {
		var out []string
		for line := range strings.Lines(log) {
			if strings.Contains(line, "ALLOWED_HOSTS") {
				out = append(out, line)
			}
		}
		return out
	}

	t.Run("a refused entry is reported by position and the rest keeps serving", func(t *testing.T) {
		var buf bytes.Buffer
		capture.SwapDefault(t, slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn})))

		// The third entry, counting the blank second, is a URL no Host can match.
		const refused = "http://shell.example.net"
		setServerEnv(t, map[string]string{"ALLOWED_HOSTS": "localhost,," + refused + ",192.168.1.5"})
		cfg, err := loadConfig()
		if err != nil {
			t.Fatalf("loadConfig() error: %v; a refused entry must not fail start", err)
		}
		lines := warnLines(buf.String())
		if len(lines) != 1 {
			t.Fatalf("warn lines naming ALLOWED_HOSTS = %q, want exactly one", lines)
		}
		if !strings.Contains(lines[0], "level=WARN") || !strings.Contains(lines[0], "positions=[3]") {
			t.Errorf("warn line %q, want a WARN naming positions=[3]", lines[0])
		}
		if strings.Contains(buf.String(), "shell.example.net") {
			t.Errorf("warn log %q names the refused entry's text; only its position may be logged", buf.String())
		}

		var ready health.Status
		ready.Set(true)
		h := newTestHandler(t, cfg, &ready, nil)
		for host, want := range map[string]int{
			"localhost:7681":         http.StatusOK,
			"192.168.1.5:7681":       http.StatusOK,
			"shell.example.net:7681": http.StatusForbidden,
		} {
			req := httptest.NewRequest(http.MethodGet, "http://"+host+"/", nil)
			req.RemoteAddr = "192.168.1.50:44444"
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != want {
				t.Errorf("GET / on Host %s = %d, want %d", host, rec.Code, want)
			}
		}
	})

	t.Run("an all-refused list admits only loopback", func(t *testing.T) {
		var buf bytes.Buffer
		capture.SwapDefault(t, slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn})))

		setServerEnv(t, map[string]string{"ALLOWED_HOSTS": ":9999"})
		cfg, err := loadConfig()
		if err != nil {
			t.Fatalf("loadConfig() error: %v; a refused entry must not fail start", err)
		}
		if lines := warnLines(buf.String()); len(lines) != 1 || !strings.Contains(lines[0], "positions=[1]") {
			t.Errorf("warn lines naming ALLOWED_HOSTS = %q, want exactly one naming positions=[1]", lines)
		}
		if strings.Contains(buf.String(), ":9999") {
			t.Errorf("warn log %q names the refused entry's text", buf.String())
		}
		if allows(t, cfg.hostPolicy, "term.example.com:7681", "192.168.1.50:44444") {
			t.Error("a remote request was admitted; an all-refused list must keep the host check active")
		}
		if !allows(t, cfg.hostPolicy, "127.0.0.1:7681", "127.0.0.1:54321") {
			t.Error("the loopback healthcheck was refused; the loopback exemption must survive an all-refused list")
		}
	})
}

// hostPolicyFor builds an active HostPolicy from entries with this app's
// options (loopback carve-out + the ALLOWED_HOSTS 403 message), failing the
// test on any invalid entry — handler tests configure only valid lists.
func hostPolicyFor(t *testing.T, entries ...string) *httpserver.HostPolicy {
	t.Helper()
	policy, refused := httpserver.ParseHostSetting("ALLOWED_HOSTS", entries,
		httpserver.WithLoopbackExempt(true))
	if len(refused.Setting) > 0 {
		t.Fatalf("test allowlist has refused entries at %v", refused.Setting)
	}
	return policy
}

// TestHostAllowlistGatesRoutes pins the ALLOWED_HOSTS anti-DNS-rebinding
// gate through the real middleware stack: a rebinding attack makes an
// attacker-controlled hostname resolve to this server, so Origin and Host
// AGREE and an origin check alone admits the request — the exact-host
// allowlist must reject it BEFORE the terminal routes, while an allowed
// Host still reaches them. Also pins that X-Forwarded-Host cannot smuggle
// an allowed name, the loopback peer+Host carve-out, and that a zero-value
// config stays permissive.
func TestHostAllowlistGatesRoutes(t *testing.T) {
	var ready health.Status
	ready.Set(true)
	cfg := config{hostPolicy: hostPolicyFor(t, "term.example.com")}
	h := newTestHandler(t, cfg, &ready, nil)

	do := func(host, xfh, remoteAddr string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "http://"+host+"/healthz", nil)
		if xfh != "" {
			req.Header.Set("X-Forwarded-Host", xfh)
		}
		if remoteAddr != "" {
			req.RemoteAddr = remoteAddr
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	cases := []struct {
		name       string
		host       string
		xfh        string
		remoteAddr string
		want       int
	}{
		{name: "rebound host rejected", host: "attacker.evil:7681", remoteAddr: "192.168.1.50:44444", want: http.StatusForbidden},
		{name: "allowed host passes", host: "term.example.com:7681", remoteAddr: "192.168.1.50:44444", want: http.StatusOK},
		{name: "X-Forwarded-Host cannot smuggle an allowed name", host: "attacker.evil:7681", xfh: "term.example.com", remoteAddr: "192.168.1.50:44444", want: http.StatusForbidden},
		{name: "healthcheck shape: loopback peer + loopback Host admitted", host: "127.0.0.1:7681", remoteAddr: "127.0.0.1:54321", want: http.StatusOK},
		{name: "rebinding via same-host browser: loopback peer + attacker Host rejected", host: "attacker.evil:7681", remoteAddr: "127.0.0.1:54321", want: http.StatusForbidden},
		{name: "forged loopback Host from remote peer rejected", host: "127.0.0.1:7681", remoteAddr: "192.168.1.50:44444", want: http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(tc.host, tc.xfh, tc.remoteAddr)
			if rec.Code != tc.want {
				t.Errorf("GET Host %s (peer %s) = %d, want %d", tc.host, tc.remoteAddr, rec.Code, tc.want)
			}
			if tc.want == http.StatusForbidden {
				if body := rec.Body.String(); !strings.Contains(body, "host_not_allowed") || !strings.Contains(body, "ALLOWED_HOSTS") {
					t.Errorf("403 body = %q, want the host_not_allowed envelope naming ALLOWED_HOSTS", body)
				}
			}
		})
	}
}

// TestHostAllowlistRunsBeforeBasicAuth pins the middleware ordering contract:
// the host gate rejects an unauthorized Host with 403 BEFORE any credential
// evaluation (valid credentials do not rescue a disallowed Host), while an
// allowed Host still hits basic auth (401 without credentials, 200 with).
func TestHostAllowlistRunsBeforeBasicAuth(t *testing.T) {
	var ready health.Status
	ready.Set(true)
	cfg := config{
		username:   "admin",
		password:   masked.NewSecret("pw"),
		hostPolicy: hostPolicyFor(t, "term.example.com"),
	}
	h := newTestHandler(t, cfg, &ready, nil)

	do := func(host string, withCreds bool) int {
		req := httptest.NewRequest(http.MethodGet, "http://"+host+"/", nil)
		req.RemoteAddr = "192.168.1.50:44444"
		if withCreds {
			req.SetBasicAuth("admin", "pw")
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}

	if got := do("attacker.evil:7681", true); got != http.StatusForbidden {
		t.Errorf("disallowed Host with valid credentials = %d, want 403 (the host gate must run before auth)", got)
	}
	if got := do("term.example.com:7681", false); got != http.StatusUnauthorized {
		t.Errorf("allowed Host without credentials = %d, want 401 (auth still gates an allowed host)", got)
	}
	if got := do("term.example.com:7681", true); got != http.StatusOK {
		t.Errorf("allowed Host with valid credentials = %d, want 200", got)
	}
}

func TestRouteSessionsReachesREST(t *testing.T) {
	var ready health.Status
	var wsHit, restHit, eventsHit atomic.Bool
	ready.Set(true)
	h, err := newHandler(&config{}, terminal.SessionHandlers{WS: stubHandler{hit: &wsHit}, REST: stubHandler{hit: &restHit}, Events: stubHandler{hit: &eventsHit}}, &ready)
	if err != nil {
		t.Fatalf("newHandler() error: %v", err)
	}
	// GET /api/sessions (list) and DELETE /api/sessions/{id} (close) both reach
	// the REST handler; neither reaches the SSE handler.
	for _, tc := range []struct{ method, path string }{
		{http.MethodGet, "/api/sessions"},
		{http.MethodDelete, "/api/sessions/abc123"},
	} {
		restHit.Store(false)
		eventsHit.Store(false)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, pageRequest(tc.method, tc.path, nil))
		if !restHit.Load() {
			t.Errorf("%s %s did not reach the REST handler", tc.method, tc.path)
		}
		if eventsHit.Load() {
			t.Errorf("%s %s wrongly reached the SSE handler", tc.method, tc.path)
		}
	}
}

// TestSessionJSONIsGzipped pins the compression layer of newHandler: a session
// JSON body past the 1 KiB threshold is gzipped for a client offering gzip
// (RFC 9110 section 8.4.1.3) and sent as identity to one that does not, both
// with Vary: Accept-Encoding (section 12.5.5) so a cache keeps them apart.
func TestSessionJSONIsGzipped(t *testing.T) {
	type listing struct {
		Titles []string `json:"titles"`
	}
	payload := listing{Titles: strings.Fields(strings.Repeat("session-title ", 200))}
	want, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	if len(want) < 1024 {
		t.Fatalf("fixture body is %d bytes, want at least 1024 to cross the gzip threshold", len(want))
	}
	rest := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		httpserver.WriteJSON(w, payload)
	})
	var ready health.Status
	ready.Set(true)
	h, err := newHandler(&config{}, terminal.SessionHandlers{WS: stubHandler{}, REST: rest, Events: stubHandler{}}, &ready)
	if err != nil {
		t.Fatalf("newHandler() error: %v", err)
	}

	t.Run("gzip-offering client gets a gzip body", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/sessions", http.NoBody)
		req.Header.Set("Accept-Encoding", "gzip")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if ce := rec.Header().Get("Content-Encoding"); ce != "gzip" {
			t.Fatalf("Content-Encoding = %q, want gzip for a %d-byte JSON body", ce, len(want))
		}
		if v := rec.Header().Get("Vary"); !strings.Contains(v, "Accept-Encoding") {
			t.Errorf("Vary = %q, want it to name Accept-Encoding", v)
		}
		zr, err := gzip.NewReader(rec.Body)
		if err != nil {
			t.Fatalf("gzip.NewReader: %v", err)
		}
		got, err := io.ReadAll(zr)
		if err != nil {
			t.Fatalf("read gzip body: %v", err)
		}
		if strings.TrimSpace(string(got)) != string(want) {
			t.Errorf("decompressed body = %q, want %q", got, want)
		}
	})

	t.Run("client without Accept-Encoding gets identity", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/sessions", http.NoBody))

		if ce := rec.Header().Get("Content-Encoding"); ce != "" {
			t.Errorf("Content-Encoding = %q, want none for a client that offers no coding", ce)
		}
		if v := rec.Header().Get("Vary"); !strings.Contains(v, "Accept-Encoding") {
			t.Errorf("Vary = %q, want it to name Accept-Encoding on the identity response too", v)
		}
		if got := strings.TrimSpace(rec.Body.String()); got != string(want) {
			t.Errorf("body = %q, want %q", got, want)
		}
	})
}

func TestRouteEventsReachesSSE(t *testing.T) {
	var ready health.Status
	var wsHit, restHit, eventsHit atomic.Bool
	ready.Set(true)
	h, err := newHandler(&config{}, terminal.SessionHandlers{WS: stubHandler{hit: &wsHit}, REST: stubHandler{hit: &restHit}, Events: stubHandler{hit: &eventsHit}}, &ready)
	if err != nil {
		t.Fatalf("newHandler() error: %v", err)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/sessions/events", nil))
	// The status SSE path must route to the events handler, NOT the REST subtree
	// (a precedence check: /api/sessions/events is more specific than /api/sessions/).
	if !eventsHit.Load() {
		t.Error("/api/sessions/events did not reach the SSE handler")
	}
	if restHit.Load() {
		t.Error("/api/sessions/events wrongly reached the REST handler")
	}
}

// TestEventsRouteStreamsThroughMiddleware is the server-side regression guard
// for the SSE status stream. It drives the REAL engine EventsHandler through the
// full newHandler middleware chain (httpserver.Logging -> Recoverer -> Gzip ->
// ... -> mux) over a real socket, and asserts the
// stream opens and flushes an event. httpserver.Logging wraps the ResponseWriter in
// a StatusRecorder (the /api/sessions/events path is not skipped), and the
// client offers gzip, so this pins that the SSE stream still flushes, as
// identity, through both wrappers.
func TestEventsRouteStreamsThroughMiddleware(t *testing.T) {
	factory := func(terminal.SessionID) *terminal.Handler {
		return terminal.NewHandler([]string{"/bin/cat"}, terminal.WithLogger(nil))
	}
	mgr := terminal.NewSessionManager(factory, terminal.WithManagerLogger(nil))
	t.Cleanup(func() { shutdownManager(t, mgr) })
	id, err := mgr.Create()
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	var ready health.Status
	ready.Set(true)
	h, err := newHandler(&config{}, terminal.SessionHandlers{WS: stubHandler{}, REST: stubHandler{}, Events: mgr.EventsHandler()}, &ready)
	if err != nil {
		t.Fatalf("newHandler() error: %v", err)
	}
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/api/sessions/events", nil)
	// Set explicitly so the transport neither decompresses nor strips Content-Encoding.
	req.Header.Set("Accept-Encoding", "gzip")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET /api/sessions/events: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200 (SSE must flush through the access-log recorder, not 500)", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("Content-Type = %q, want text/event-stream", ct)
	}
	if ce := resp.Header.Get("Content-Encoding"); ce != "" {
		t.Fatalf("Content-Encoding = %q, want none: a compressed event stream is buffered", ce)
	}
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		if line := sc.Text(); strings.HasPrefix(line, "data:") && strings.Contains(line, string(id)) {
			return // an event flushed through the middleware chain
		}
	}
	t.Fatalf("SSE stream delivered no data through the middleware (scan err: %v)", sc.Err())
}

// sessionCreateBurst pins sessionCreateGate's burst as this app's documented
// contract (six creates, then 429), so a tuning change has to update the docs.
const sessionCreateBurst = 6

func TestCreateRateLimit(t *testing.T) {
	var ready health.Status
	var restHit atomic.Bool
	ready.Set(true)
	h, err := newHandler(&config{}, terminal.SessionHandlers{WS: stubHandler{}, REST: stubHandler{hit: &restHit}, Events: stubHandler{}}, &ready)
	if err != nil {
		t.Fatalf("newHandler() error: %v", err)
	}
	post := func() int {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, pageRequest(http.MethodPost, "/api/sessions", nil))
		return rec.Code
	}
	// Seen acks from every open page draw no create token: more of them than the
	// burst all reach the REST handler, and the whole create burst is still left.
	for i := range sessionCreateBurst + 1 {
		restHit.Store(false)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, pageRequest(http.MethodPut, "/api/sessions/x/seen", strings.NewReader(`{"seq":1}`)))
		if rec.Code == http.StatusTooManyRequests || !restHit.Load() {
			t.Fatalf("seen ack %d = %d (reached REST: %v), want it passed to the REST handler", i+1, rec.Code, restHit.Load())
		}
	}
	// The preset burst of creates is allowed; the next is throttled 429.
	allowed := 0
	for range sessionCreateBurst {
		if post() == http.StatusOK {
			allowed++
		}
	}
	if allowed != sessionCreateBurst {
		t.Errorf("allowed %d creates in the burst, want %d", allowed, sessionCreateBurst)
	}
	if code := post(); code != http.StatusTooManyRequests {
		t.Errorf("create past the burst = %d, want 429", code)
	}
	// GET (list) is never rate-limited even after the create burst is exhausted.
	restHit.Store(false)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/sessions", nil))
	if !restHit.Load() {
		t.Error("GET /api/sessions was blocked by the create rate limiter")
	}
}

// TestCreateRateLimitEnvelope pins the throttled create's answer on the wire:
// the rate_limited code, this app's message and remediation, and a Retry-After.
func TestCreateRateLimitEnvelope(t *testing.T) {
	var ready health.Status
	ready.Set(true)
	h, err := newHandler(&config{}, terminal.SessionHandlers{WS: stubHandler{}, REST: stubHandler{}, Events: stubHandler{}}, &ready)
	if err != nil {
		t.Fatalf("newHandler() error: %v", err)
	}
	var rec *httptest.ResponseRecorder
	for range sessionCreateBurst + 1 {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, pageRequest(http.MethodPost, terminal.SessionsPath, nil))
	}
	var envelope httpserver.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil || rec.Code != http.StatusTooManyRequests {
		t.Fatalf("create past the burst = %d %q, want a 429 JSON envelope", rec.Code, rec.Body.String())
	}
	const remediation = "Wait for the Retry-After delay, then open the terminal again."
	if envelope.Code != "rate_limited" || envelope.Message != "session creation rate exceeded" || envelope.Remediation != remediation {
		t.Errorf("throttled create envelope = %+v, want code rate_limited, message %q, remediation %q", envelope, "session creation rate exceeded", remediation)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Error("throttled create has no Retry-After header")
	}
}

// TestSessionSeenRoute pins that the engine's seen route is reachable through
// the app's own chain, so a read on one device clears the unread dot on others.
func TestSessionSeenRoute(t *testing.T) {
	factory := func(terminal.SessionID) *terminal.Handler {
		return terminal.NewHandler([]string{"/bin/cat"}, terminal.WithLogger(nil))
	}
	mgr := terminal.NewSessionManager(factory, terminal.WithManagerLogger(nil))
	t.Cleanup(func() { shutdownManager(t, mgr) })
	id, err := mgr.Create()
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	var ready health.Status
	ready.Set(true)
	h, err := newHandler(&config{}, terminal.SessionHandlers{WS: stubHandler{}, REST: mgr.RESTHandler(), Events: stubHandler{}}, &ready)
	if err != nil {
		t.Fatalf("newHandler() error: %v", err)
	}
	for _, tc := range []struct {
		name string
		id   string
		body string
		want int
	}{
		{"a live session", string(id), `{"seq":0}`, http.StatusNoContent},
		{"an unknown session", "deadbeef", `{"seq":0}`, http.StatusNotFound},
		{"a body without seq", string(id), `{}`, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, pageRequest(http.MethodPut, "/api/sessions/"+tc.id+"/seen", strings.NewReader(tc.body)))
			if rec.Code != tc.want {
				t.Errorf("PUT seen %s = %d, want %d; body %q", tc.body, rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}

// TestCreateRateLimitRefillsOverTime pins token-bucket recovery: after the burst is
// exhausted, idle time refills tokens so creation is permitted again.
func TestCreateRateLimitRefillsOverTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var ready health.Status
		ready.Set(true)
		h, err := newHandler(&config{}, terminal.SessionHandlers{WS: stubHandler{}, REST: stubHandler{}, Events: stubHandler{}}, &ready)
		if err != nil {
			t.Fatalf("newHandler() error: %v", err)
		}
		post := func() int {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, pageRequest(http.MethodPost, "/api/sessions", nil))
			return rec.Code
		}
		for range sessionCreateBurst {
			post()
		}
		if code := post(); code != http.StatusTooManyRequests {
			t.Fatalf("post immediately after exhausting the burst = %d, want 429", code)
		}
		// synctest.Sleep advances the bubble clock AND waits for every goroutine in it
		// to settle, so the shared bucket's own bookkeeping is quiescent before the
		// next post reads it. time.Sleep alone advances the clock and asserts against
		// whatever state the bubble happens to be in.
		synctest.Sleep(2 * time.Second) // virtual clock: refills ~2 tokens
		if code := post(); code != http.StatusOK {
			t.Errorf("post after a 2s refill = %d, want 200 (bucket must recover)", code)
		}
	})
}

func TestRouteStaticServesIndex(t *testing.T) {
	var ready health.Status
	ready.Set(true)
	h := newTestHandler(t, config{}, &ready, nil)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/ = %d, want 200 (static index should be served from embed.FS)", rec.Code)
	}
}

func TestStaticHandlerETagAndRevalidation(t *testing.T) {
	var ready health.Status
	ready.Set(true)
	h := newTestHandler(t, config{}, &ready, nil)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	etag := rec.Header().Get("ETag")
	if etag == "" {
		t.Fatal("static response has no ETag; the browser cannot revalidate the embedded bundle and re-downloads it every load")
	}
	if !strings.HasPrefix(etag, `"`) || !strings.HasSuffix(etag, `"`) {
		t.Errorf("ETag = %q, want a quoted opaque validator", etag)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-cache, must-revalidate" {
		t.Errorf("Cache-Control = %q, want %q", cc, "no-cache, must-revalidate")
	}

	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/", nil)
	req2.Header.Set("If-None-Match", etag)
	h.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusNotModified {
		t.Fatalf("conditional GET / with matching If-None-Match = %d, want 304", rec2.Code)
	}
	if rec2.Body.Len() != 0 {
		t.Errorf("304 response body = %q, want empty", rec2.Body.String())
	}
}

// The gzip negotiation/precompute unit tests (TestAcceptsGzip,
// TestIfNoneMatchContains, TestGzipAsset, TestGzipAssetContentTypeFallback,
// TestServeGzip) moved to httpserver with the static-serving mechanism
// (static_test.go there). What stays here is the app-level contract below:
// the assembled handler still negotiates gzip and revalidates via ETags.

func TestStaticHandlerGzipNegotiation(t *testing.T) {
	var ready health.Status
	ready.Set(true)
	h := newTestHandler(t, config{}, &ready, nil)

	t.Run("offering gzip yields a compressed body that decodes to the identity bytes", func(t *testing.T) {
		idRec := httptest.NewRecorder()
		h.ServeHTTP(idRec, httptest.NewRequest(http.MethodGet, "/", nil))
		identity := bytes.Clone(idRec.Body.Bytes())

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Accept-Encoding", "gzip")
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET / (gzip) = %d, want 200", rec.Code)
		}
		if got := rec.Header().Get("Content-Encoding"); got != "gzip" {
			t.Errorf("Content-Encoding = %q, want %q", got, "gzip")
		}
		if got := rec.Header().Get("Vary"); !strings.Contains(got, "Accept-Encoding") {
			t.Errorf("Vary = %q, want it to contain %q", got, "Accept-Encoding")
		}
		if etag := rec.Header().Get("ETag"); !strings.HasSuffix(etag, `-gz"`) {
			t.Errorf("gzip ETag = %q, want a distinct tag ending in -gz\"", etag)
		}
		zr, err := gzip.NewReader(bytes.NewReader(rec.Body.Bytes()))
		if err != nil {
			t.Fatalf("response body is not valid gzip: %v", err)
		}
		decoded, err := io.ReadAll(zr)
		if err != nil {
			t.Fatalf("read gzip body: %v", err)
		}
		if !bytes.Equal(decoded, identity) {
			t.Error("gzip response body did not decode to the identity (uncompressed) response bytes")
		}
	})

	t.Run("without Accept-Encoding the identity path serves uncompressed bytes", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET / = %d, want 200", rec.Code)
		}
		if got := rec.Header().Get("Content-Encoding"); got != "" {
			t.Errorf("Content-Encoding = %q, want empty on the identity path", got)
		}
		if etag := rec.Header().Get("ETag"); strings.HasSuffix(etag, `-gz"`) {
			t.Errorf("identity ETag = %q, must not carry the -gz suffix", etag)
		}
	})

	t.Run("conditional gzip GET with the gz ETag yields 304", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Accept-Encoding", "gzip")
		h.ServeHTTP(rec, req)
		gzEtag := rec.Header().Get("ETag")
		if gzEtag == "" {
			t.Fatal("first gzip GET returned no ETag")
		}

		rec2 := httptest.NewRecorder()
		req2 := httptest.NewRequest(http.MethodGet, "/", nil)
		req2.Header.Set("Accept-Encoding", "gzip")
		req2.Header.Set("If-None-Match", gzEtag)
		h.ServeHTTP(rec2, req2)
		if rec2.Code != http.StatusNotModified {
			t.Fatalf("conditional gzip GET with the gz ETag = %d, want 304", rec2.Code)
		}
		if rec2.Body.Len() != 0 {
			t.Errorf("304 body len = %d, want 0", rec2.Body.Len())
		}
	})
}

// TestAccessLogRedactsSessionTokenPaths pins the WithTemplatePathsUnder wiring
// in newHandler: the token-bearing /api/sessions/{id} REST paths (the /ws
// attach capability token) must log the token-free route template, never the
// raw id, while /healthz stays skipped and exact-path routes keep their real
// path. A regression here leaks live session tokens to every log reader
// (CWE-532). Serial: swaps the process-global default logger. Uses the
// ENGINE's real REST handler, not a stub, so the recorded template comes
// from the route table the mux actually matched.
func TestAccessLogRedactsSessionTokenPaths(t *testing.T) {
	var buf bytes.Buffer
	capture.SwapDefault(t, slog.New(slog.NewTextHandler(&buf, nil)))

	var ready health.Status
	ready.Set(true)
	// The engine's own REST route table. The factory is never invoked (nothing
	// here creates a session), so no PTY is spawned.
	mgr := terminal.NewSessionManager(
		func(terminal.SessionID) *terminal.Handler { return terminal.NewHandler([]string{"/bin/true"}) },
		terminal.WithManagerLogger(slog.New(slog.DiscardHandler)),
	)
	t.Cleanup(func() { shutdownManager(t, mgr) })
	h, err := newHandler(&config{}, terminal.SessionHandlers{WS: stubHandler{}, REST: mgr.RESTHandler(), Events: stubHandler{}}, &ready)
	if err != nil {
		t.Fatalf("newHandler() error: %v", err)
	}

	// Each route with the METHOD the engine registers it under: the templates are
	// method-scoped, so a GET at a PUT-only route would route nowhere and prove
	// nothing.
	for _, req := range []struct{ method, path string }{
		{http.MethodPut, "/api/sessions/live-token-1234/title"},
		{http.MethodPut, "/api/sessions/live-token-abcd/pinned-title"},
		{http.MethodDelete, "/api/sessions/live-token-bcde/pinned-title"},
		{http.MethodGet, "/api/sessions/live-token-9999/future-subresource"},
		{http.MethodDelete, "/api/sessions/live-token-5678"},
		{http.MethodGet, "/api/sessions/events"},
		{http.MethodGet, "/api/sessions"},
		{http.MethodGet, "/healthz"},
	} {
		h.ServeHTTP(httptest.NewRecorder(), pageRequest(req.method, req.path, http.NoBody))
	}

	log := buf.String()
	for _, token := range []string{
		"live-token-1234", "live-token-abcd", "live-token-bcde", "live-token-9999",
		"live-token-5678",
	} {
		if strings.Contains(log, token) {
			t.Errorf("access log = %q, must never carry the raw session token %q (WithTemplatePathsUnder must rewrite the subtree's recorded path)", log, token)
		}
	}
	if !strings.Contains(log, "path=/api/sessions/{id}/title") {
		t.Errorf("access log = %q, want a template-path access line for the title route", log)
	}
	// The rename subresource must be DISTINGUISHABLE from the session-delete route,
	// not merely id-free: a suffix match on "/title" would log every rename as a
	// DELETE of the session.
	if !strings.Contains(log, "path=/api/sessions/{id}/pinned-title") {
		t.Errorf("access log = %q, want a template-path access line for the rename route", log)
	}
	// An unserved subresource is recorded as unmatched, not collapsed onto a
	// route it is not; the marker is the library's.
	if !strings.Contains(log, "path=/api/sessions/(unmatched)") {
		t.Errorf("access log = %q, want an unmatched-subresource access line", log)
	}
	if !strings.Contains(log, "path=/api/sessions/{id}") {
		t.Errorf("access log = %q, want a template-path access line for the id route", log)
	}
	if !strings.Contains(log, "path=/api/sessions/events") {
		t.Errorf("access log = %q, want the SSE route's REAL path (the events carve-out must not be template-rewritten)", log)
	}
	if !strings.Contains(log, "path=/api/sessions ") {
		t.Errorf("access log = %q, want the exact create/list path unchanged (it misses the subtree prefix)", log)
	}
	if strings.Contains(log, "path=/healthz") {
		t.Errorf("access log = %q, want /healthz skipped entirely", log)
	}
}

// TestProbeAccessLinesAtDebug pins the WithProbeLogLevel contract on /healthz:
// every probe line, a failing 503 included, is logged at Debug, so a standing
// failure writes no line every 30 seconds at the default level. Serial: swaps
// the process-global default logger.
func TestProbeAccessLinesAtDebug(t *testing.T) {
	var buf bytes.Buffer
	capture.SwapDefault(t, slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))

	var ready health.Status // zero value: not serving, /healthz answers 503
	h, err := newHandler(&config{}, terminal.SessionHandlers{WS: stubHandler{}, REST: stubHandler{}, Events: stubHandler{}}, &ready)
	if err != nil {
		t.Fatalf("newHandler() error: %v", err)
	}

	for _, tc := range []struct {
		name   string
		status string
		set    bool
	}{
		{"failing", "status=503", false},
		{"healthy", "status=200", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ready.Set(tc.set)
			buf.Reset()
			h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/healthz", http.NoBody))
			log := buf.String()
			if !strings.Contains(log, "level=DEBUG") || !strings.Contains(log, "path=/healthz") || !strings.Contains(log, tc.status) {
				t.Errorf("access log = %q, want the /healthz line at Debug with %s", log, tc.status)
			}
			if strings.Contains(log, "level=ERROR") || strings.Contains(log, "level=WARN msg=http") {
				t.Errorf("access log = %q, want no probe line above Debug", log)
			}
		})
	}
}

// TestWebSocketUpgradeSkippedButRefusalLogged pins the WithSkipUpgrades
// wiring: a COMPLETED upgrade must emit NO access line, since the handshake
// ends the HTTP exchange and a line would carry a session-length duration
// and a status net/http never sent. A REFUSED handshake (the uniform 426, a
// malformed key's 400, the engine's cross-origin 403, basicAuth's 401) must
// still be logged — what an operator greps when a browser cannot attach.
// WithSkipPaths("/ws") satisfies the first half but silently breaks the
// second, which is the regression this pins.
func TestWebSocketUpgradeSkippedButRefusalLogged(t *testing.T) {
	var buf bytes.Buffer
	capture.SwapDefault(t, slog.New(slog.NewTextHandler(&buf, nil)))

	// serveWS drives GET /ws through the real chain with a stub that answers
	// status, and returns whatever the access logger emitted.
	serveWS := func(t *testing.T, status int) string {
		t.Helper()
		buf.Reset()
		var ready health.Status
		ready.Set(true)
		ws := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) })
		h, err := newHandler(&config{}, terminal.SessionHandlers{WS: ws, REST: stubHandler{}, Events: stubHandler{}}, &ready)
		if err != nil {
			t.Fatalf("newHandler() error: %v", err)
		}
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/ws", http.NoBody))
		return buf.String()
	}

	// 101 is what coder/websocket records before it hijacks, so this is the
	// shape a real completed upgrade takes through the StatusRecorder.
	if log := serveWS(t, http.StatusSwitchingProtocols); strings.Contains(log, "path=/ws") {
		t.Errorf("access log = %q, want no line for a completed /ws upgrade (the line describes a response that no longer exists)", log)
	}
	if log := serveWS(t, http.StatusUpgradeRequired); !strings.Contains(log, "path=/ws") {
		t.Errorf("access log = %q, want a refused /ws handshake logged (WithSkipUpgrades must suppress ONLY a completed upgrade)", log)
	}
}

// TestSessionLoggerTruncatesSessionID pins the session-token log boundary in
// main's handler factory. The session id doubles as the /ws attach + resume
// capability token, and AUTH_PASSWORD is optional, so in the unauthenticated
// posture a full id in an aggregated log is enough for anyone with log-read
// reach to attach to a live terminal (CWE-532). The factory binds only
// terminal.LogID's truncated form; this drives the real session
// manager through it. Serial: swaps the process-global default logger.
func TestSessionLoggerTruncatesSessionID(t *testing.T) {
	var buf bytes.Buffer
	capture.SwapDefault(t, slog.New(slog.NewTextHandler(&buf, nil)))

	scrollbackLines := 100
	cfg := config{command: []string{"/bin/cat"}, scrollback: &scrollbackLines}
	mgr := terminal.NewSessionManager(sessionFactory(&cfg), terminal.WithManagerLogger(slog.Default()))
	t.Cleanup(func() { shutdownManager(t, mgr) })
	id, err := mgr.Create()
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if len(id) <= 8 {
		t.Fatalf("session id %q is too short to exercise truncation", id)
	}

	log := buf.String()
	if strings.Contains(log, string(id)) {
		t.Errorf("log = %q, must never carry the FULL session id %q (it is the /ws resume capability token)", log, id)
	}
	want := terminal.LogID(id)
	if !strings.Contains(log, want) {
		t.Errorf("log = %q, want the engine's LogID form %q for correlation", log, want)
	}
}

// The documented limits (docs/configuration.md): this many wrong passwords from
// one address, and from all together, then 429.
const (
	failedAuthBurst   = 10
	failedAuthOverall = 60
)

// authThrottleHandler builds the real stack with Basic auth configured, plus a
// requester that drives one GET / through it either with the correct
// credentials or with a wrong password.
func authThrottleHandler(t *testing.T) func(validCreds bool) *httptest.ResponseRecorder {
	t.Helper()
	var ready health.Status
	ready.Set(true)
	h := newTestHandler(t, config{username: "admin", password: masked.NewSecret("pw")}, &ready, nil)
	do := func(validCreds bool) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		if validCreds {
			req.SetBasicAuth("admin", "pw")
		} else {
			req.SetBasicAuth("admin", "wrong")
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	return do
}

// TestFailedAuthThrottle pins the limit on wrong passwords in front of an
// interactive remote shell: failures count, success and a request without a pair
// do not, and the refusal is this app's own envelope.
// TestGuessingStopsAtTheLimit holds what the limit is for.
func TestFailedAuthThrottle(t *testing.T) {
	t.Run("failed attempts draw tokens and are 429 past the burst", func(t *testing.T) {
		do := authThrottleHandler(t)
		for i := range failedAuthBurst {
			if code := do(false).Code; code != http.StatusUnauthorized {
				t.Fatalf("failed attempt %d = %d, want 401 (the burst must still reach the gate)", i+1, code)
			}
		}
		if code := do(false).Code; code != http.StatusTooManyRequests {
			t.Errorf("failed attempt past the burst = %d, want 429", code)
		}
	})

	t.Run("valid credentials never draw a token", func(t *testing.T) {
		do := authThrottleHandler(t)
		// Three times the burst in valid requests. If any of them consumed a
		// token, the single failed attempt afterwards would be 429 instead of
		// reaching the gate — which is the whole reason the predicate asks
		// "did this attempt FAIL?" rather than "is this route authenticated?".
		for i := range failedAuthBurst * 3 {
			if code := do(true).Code; code != http.StatusOK {
				t.Fatalf("valid request %d = %d, want 200", i+1, code)
			}
		}
		if code := do(false).Code; code != http.StatusUnauthorized {
			t.Errorf("first failed attempt after %d valid ones = %d, want 401 (valid requests must not spend tokens)",
				failedAuthBurst*3, code)
		}
	})

	t.Run("a request without a user name and password spends no token and is asked for them", func(t *testing.T) {
		var ready health.Status
		ready.Set(true)
		h := newTestHandler(t, config{username: "admin", password: masked.NewSecret("pw")}, &ready, nil)
		get := func(authorization string) *httptest.ResponseRecorder {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if authorization != "" {
				req.Header.Set("Authorization", authorization)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			return rec
		}
		basic := func(user, pass string) string {
			return "Basic " + base64.StdEncoding.EncodeToString([]byte(user+":"+pass))
		}
		noPair := []string{"", "Basic not base64", "Bearer abc"}
		wrong := []string{basic("admin", "wrong"), basic("admin", ""), basic("", "pw"), basic("", "")}

		for range failedAuthBurst {
			for _, authorization := range noPair {
				get(authorization)
			}
		}
		for i := range failedAuthBurst {
			if code := get(wrong[i%len(wrong)]).Code; code != http.StatusUnauthorized {
				t.Fatalf("failed attempt %d = %d, want 401 (the requests before it were no attempts)", i+1, code)
			}
		}
		for _, authorization := range wrong {
			if code := get(authorization).Code; code != http.StatusTooManyRequests {
				t.Errorf("Authorization %q past the burst = %d, want 429", authorization, code)
			}
		}
		// The 401 opens the browser's sign-in window, the only way in for a new one.
		for _, authorization := range noPair {
			rec := get(authorization)
			if rec.Code != http.StatusUnauthorized || rec.Header().Get("WWW-Authenticate") == "" {
				t.Errorf("Authorization %q with the bucket empty = %d, WWW-Authenticate %q, want 401 with a challenge",
					authorization, rec.Code, rec.Header().Get("WWW-Authenticate"))
			}
		}
	})

	t.Run("429 carries the app envelope and a Retry-After hint", func(t *testing.T) {
		do := authThrottleHandler(t)
		for range failedAuthBurst {
			do(false)
		}
		rec := do(false)
		if rec.Code != http.StatusTooManyRequests {
			t.Fatalf("status = %d, want 429", rec.Code)
		}
		if body := rec.Body.String(); !strings.Contains(body, "too_many_auth_failures") {
			t.Errorf("429 body = %q, want the too_many_auth_failures code (what log queries and alert rules key on)", body)
		}
		if body := rec.Body.String(); !strings.Contains(body, "AUTH_USERNAME/AUTH_PASSWORD") {
			t.Errorf("429 body = %q, want the message naming the credentials to check", body)
		}
		if ra := rec.Header().Get("Retry-After"); ra == "" {
			t.Error("429 has no Retry-After; a legitimate operator retrying a rotated credential has nothing to wait on")
		}
	})

	t.Run("a disallowed Host is 403 and spends no token", func(t *testing.T) {
		var ready health.Status
		ready.Set(true)
		cfg := config{username: "admin", password: masked.NewSecret("pw"), hostPolicy: hostPolicyFor(t, "term.example.com")}
		h := newTestHandler(t, cfg, &ready, nil)
		get := func(host, pass string) int {
			req := httptest.NewRequest(http.MethodGet, "http://"+host+"/", nil)
			req.RemoteAddr = "192.168.1.50:44444"
			req.SetBasicAuth("admin", pass)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			return rec.Code
		}
		// The host gate stays OUTSIDE the limit: a rebinding page's request is no
		// login, so it must not use up the limit of the operator's own address.
		for i := range failedAuthBurst * 2 {
			if code := get("attacker.evil:7681", "wrong"); code != http.StatusForbidden {
				t.Fatalf("disallowed-Host request %d = %d, want 403", i+1, code)
			}
		}
		if code := get("term.example.com:7681", "wrong"); code != http.StatusUnauthorized {
			t.Errorf("first real failed attempt after %d rejected hosts = %d, want 401 (403s must not spend tokens)",
				failedAuthBurst*2, code)
		}
	})
}

// TestGuessingStopsAtTheLimit pins that the limit bounds guessing: past it the
// right password is answered like a wrong one, so a guesser cannot find it. It
// also pins who is not locked out by somebody else's guesses.
func TestGuessingStopsAtTheLimit(t *testing.T) {
	type req struct {
		addr, pass, path, cookie string
	}
	setup := func(t *testing.T, cfg config) func(req) *httptest.ResponseRecorder {
		t.Helper()
		var ready health.Status
		ready.Set(true)
		cfg.username, cfg.password = "admin", masked.NewSecret("pw")
		h := newTestHandler(t, cfg, &ready, nil)
		return func(q req) *httptest.ResponseRecorder {
			r := httptest.NewRequest(http.MethodGet, cmp.Or(q.path, "/"), nil)
			r.RemoteAddr = q.addr + ":44444"
			r.SetBasicAuth("admin", q.pass)
			if q.cookie != "" {
				r.AddCookie(&http.Cookie{Name: knownBrowserCookie, Value: q.cookie})
			}
			if q.path == terminal.WSPath {
				for name, value := range map[string]string{
					"Connection": "Upgrade", "Upgrade": "websocket", "Sec-WebSocket-Version": "13", "Sec-WebSocket-Key": "dGhlIHNhbXBsZSBub25jZQ==",
				} {
					r.Header.Set(name, value)
				}
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, r)
			return rec
		}
	}
	const guesser, owner = "192.0.2.10", "192.0.2.20"
	guess := func(t *testing.T, do func(req) *httptest.ResponseRecorder, addr string, times int) {
		t.Helper()
		for i := range times {
			if code := do(req{addr: addr, pass: "wrong"}).Code; code != http.StatusUnauthorized {
				t.Fatalf("wrong password %d from %s = %d, want 401", i+1, addr, code)
			}
		}
	}
	cookieOf := func(rec *httptest.ResponseRecorder) *http.Cookie {
		for _, c := range rec.Result().Cookies() {
			if c.Name == knownBrowserCookie {
				return c
			}
		}
		return nil
	}

	t.Run("the right password past the limit looks like a wrong one", func(t *testing.T) {
		do := setup(t, config{})
		guess(t, do, guesser, failedAuthBurst)
		wrong, right := do(req{addr: guesser, pass: "wrong"}), do(req{addr: guesser, pass: "pw"})
		if wrong.Code != http.StatusTooManyRequests || right.Code != http.StatusTooManyRequests {
			t.Fatalf("past the limit: wrong = %d, right = %d, want 429 for both", wrong.Code, right.Code)
		}
		plain := func(rec *httptest.ResponseRecorder) (http.Header, map[string]any) {
			var body map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("body %s: %v", rec.Body, err)
			}
			// They name the request and the moment, not the password.
			delete(body, "request_id")
			delete(body, "retry_after_ms")
			h := rec.Header().Clone()
			for _, name := range []string{"X-Request-Id", "Retry-After", "Content-Length"} {
				h.Del(name)
			}
			return h, body
		}
		wrongHeader, wrongBody := plain(wrong)
		rightHeader, rightBody := plain(right)
		if !maps.EqualFunc(rightHeader, wrongHeader, slices.Equal) || !maps.Equal(rightBody, wrongBody) {
			t.Errorf("answers differ: right %v %v, wrong %v %v", rightHeader, rightBody, wrongHeader, wrongBody)
		}
		if code := do(req{addr: guesser, pass: "pw", path: terminal.WSPath}).Code; code != http.StatusTooManyRequests {
			t.Errorf("right password on %s = %d, want 429", terminal.WSPath, code)
		}
	})

	t.Run("parallel guesses share the limit", func(t *testing.T) {
		do := setup(t, config{})
		var checked atomic.Int32
		var wg sync.WaitGroup
		for range failedAuthBurst * 5 {
			wg.Go(func() {
				if do(req{addr: guesser, pass: "wrong"}).Code == http.StatusUnauthorized {
					checked.Add(1)
				}
			})
		}
		wg.Wait()
		if got := checked.Load(); got != failedAuthBurst {
			t.Errorf("%d of %d parallel guesses were checked, want %d", got, failedAuthBurst*5, failedAuthBurst)
		}
	})

	t.Run("another address signs in meanwhile", func(t *testing.T) {
		do := setup(t, config{})
		guess(t, do, guesser, failedAuthBurst)
		if code := do(req{addr: owner, pass: "pw"}).Code; code != http.StatusOK {
			t.Errorf("right password from another address = %d, want 200", code)
		}
	})

	t.Run("visitors of a trusted proxy are told apart", func(t *testing.T) {
		var ready health.Status
		ready.Set(true)
		h := newTestHandler(t, config{
			username: "admin", password: masked.NewSecret("pw"),
			trustedProxies: trusting("192.0.2.1/32"),
		}, &ready, nil)
		get := func(client, pass string) int {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.RemoteAddr = "192.0.2.1:44444"
			r.Header.Set("X-Forwarded-For", client)
			r.SetBasicAuth("admin", pass)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, r)
			return rec.Code
		}
		for range failedAuthBurst {
			get(guesser, "wrong")
		}
		if code := get(guesser, "pw"); code != http.StatusTooManyRequests {
			t.Errorf("guesser behind the proxy = %d, want 429", code)
		}
		if code := get(owner, "pw"); code != http.StatusOK {
			t.Errorf("owner behind the same proxy = %d, want 200", code)
		}
	})

	t.Run("a proxy no longer trusted speaks for nobody", func(t *testing.T) {
		var buf bytes.Buffer
		capture.SwapDefault(t, slog.New(slog.NewTextHandler(&buf, nil)))
		var ready health.Status
		ready.Set(true)
		trusted := trusting("192.0.2.1/32")
		h := newTestHandler(t, config{
			username: "admin", password: masked.NewSecret("pw"),
			trustedProxies: func() []netip.Prefix { return trusted.live() },
		}, &ready, nil)
		get := func(pass string) int {
			buf.Reset()
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.RemoteAddr = "192.0.2.1:44444"
			r.Header.Set("X-Forwarded-For", guesser)
			r.SetBasicAuth("admin", pass)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, r)
			return rec.Code
		}
		for range failedAuthBurst {
			get("wrong")
		}
		if code := get("pw"); code != http.StatusTooManyRequests || !strings.Contains(buf.String(), "client_ip="+guesser) {
			t.Errorf("while trusted = %d, log %q; want 429 for %s", code, buf.String(), guesser)
		}
		trusted = nil
		if code := get("pw"); code != http.StatusOK || !strings.Contains(buf.String(), "client_ip=192.0.2.1") {
			t.Errorf("no longer trusted = %d, log %q; want 200 for the peer 192.0.2.1", code, buf.String())
		}
	})

	t.Run("a browser that signed in is not locked out by its own address", func(t *testing.T) {
		do := setup(t, config{})
		cookie := cookieOf(do(req{addr: owner, pass: "pw"}))
		if cookie == nil {
			t.Fatal("signing in set no cookie")
		}
		if !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode || cookie.Path != "/" {
			t.Errorf("cookie = %+v, want HttpOnly, SameSite=Strict, Path=/", cookie)
		}
		guess(t, do, owner, failedAuthBurst)
		if code := do(req{addr: owner, pass: "pw", cookie: cookie.Value}).Code; code != http.StatusOK {
			t.Errorf("known browser = %d, want 200", code)
		}
		for name, forged := range map[string]string{
			"made up": "2001:db8::1/00", "altered": "2001:db8::1/" + strings.SplitN(cookie.Value, "/", 2)[1], "no seal": "x",
		} {
			if code := do(req{addr: owner, pass: "pw", cookie: forged}).Code; code != http.StatusTooManyRequests {
				t.Errorf("%s cookie = %d, want 429", name, code)
			}
		}
	})

	t.Run("a browser is told the shorter of its two waits", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			do := setup(t, config{})
			cookie := cookieOf(do(req{addr: owner, pass: "pw"})).Value
			for range failedAuthBurst { // on the browser's own limit
				do(req{addr: owner, pass: "wrong", cookie: cookie})
			}
			synctest.Sleep(10 * time.Minute)
			guess(t, do, owner, failedAuthBurst) // on the address's, by another browser there
			rec := do(req{addr: owner, pass: "pw", cookie: cookie})
			wait, err := strconv.Atoi(rec.Header().Get("Retry-After"))
			if rec.Code != http.StatusTooManyRequests || err != nil || wait > int((5*time.Minute).Seconds()) {
				t.Fatalf("answer %d, Retry-After %q, want 429 and at most the browser's 5 minutes", rec.Code, rec.Header().Get("Retry-After"))
			}
			synctest.Sleep(time.Duration(wait) * time.Second)
			if code := do(req{addr: owner, pass: "pw", cookie: cookie}).Code; code != http.StatusOK {
				t.Errorf("after the wait it was told = %d, want 200", code)
			}
		})
	})

	t.Run("a stolen cookie gives ten guesses and does not block its owner", func(t *testing.T) {
		do := setup(t, config{})
		stolen := cookieOf(do(req{addr: owner, pass: "pw"})).Value
		// Ten on the cookie's limit, then ten on the thief's own address.
		for i := range failedAuthBurst * 2 {
			if code := do(req{addr: guesser, pass: "wrong", cookie: stolen}).Code; code != http.StatusUnauthorized {
				t.Fatalf("wrong password %d with the cookie = %d, want 401 (it opens nothing)", i+1, code)
			}
		}
		if code := do(req{addr: guesser, pass: "pw", cookie: stolen}).Code; code != http.StatusTooManyRequests {
			t.Errorf("right password after both limits = %d, want 429", code)
		}
		if code := do(req{addr: owner, pass: "pw", cookie: stolen}).Code; code != http.StatusOK {
			t.Errorf("the browser it was stolen from = %d, want 200", code)
		}
	})

	t.Run("a cookie of another server run is unknown", func(t *testing.T) {
		cookie := cookieOf(setup(t, config{})(req{addr: owner, pass: "pw"})).Value
		do := setup(t, config{})
		guess(t, do, owner, failedAuthBurst)
		if code := do(req{addr: owner, pass: "pw", cookie: cookie}).Code; code != http.StatusTooManyRequests {
			t.Errorf("cookie from before the restart = %d, want 429", code)
		}
	})

	t.Run("a block ends 15 minutes after the wrong passwords", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			do := setup(t, config{})
			guess(t, do, guesser, failedAuthBurst)
			time.Sleep(15*time.Minute - time.Second)
			if code := do(req{addr: guesser, pass: "pw"}).Code; code != http.StatusTooManyRequests {
				t.Errorf("a second before = %d, want 429", code)
			}
			time.Sleep(time.Second)
			if code := do(req{addr: guesser, pass: "pw"}).Code; code != http.StatusOK {
				t.Errorf("after 15 minutes = %d, want 200", code)
			}
		})
	})

	t.Run("the cookie stays on HTTPS when a trusted proxy serves HTTPS", func(t *testing.T) {
		const proxy = "192.0.2.1"
		var ready health.Status
		ready.Set(true)
		h := newTestHandler(t, config{
			username: "admin", password: masked.NewSecret("pw"),
			trustedProxies: trusting(proxy + "/32"),
		}, &ready, nil)
		for name, tc := range map[string]struct {
			peer, proto string
			want        bool
		}{
			"proxy over HTTPS":           {peer: proxy, proto: "https", want: true},
			"proxy over HTTP":            {peer: proxy, proto: "http"},
			"stranger who claims HTTPS":  {peer: guesser, proto: "https"},
			"direct visitor, plain HTTP": {peer: owner},
		} {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.RemoteAddr = tc.peer + ":44444"
			if tc.proto != "" {
				r.Header.Set("X-Forwarded-For", owner)
				r.Header.Set("X-Forwarded-Proto", tc.proto)
			}
			r.SetBasicAuth("admin", "pw")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, r)
			if c := cookieOf(rec); c == nil || c.Secure != tc.want {
				t.Errorf("%s: cookie = %v, want Secure=%v", name, c, tc.want)
			}
		}
	})

	t.Run("only the page sets the cookie, and only for the right password", func(t *testing.T) {
		do := setup(t, config{})
		if c := cookieOf(do(req{addr: owner, pass: "wrong"})); c != nil {
			t.Errorf("a wrong password got the cookie %v", c)
		}
		if c := cookieOf(do(req{addr: owner, pass: "pw", path: "/style.css"})); c != nil {
			t.Errorf("/style.css set the cookie %v", c)
		}
	})

	t.Run("many addresses together are limited, one that signed in is not", func(t *testing.T) {
		do := setup(t, config{})
		// Signed in elsewhere first, so the mark comes from a request with the cookie.
		cookie := cookieOf(do(req{addr: "192.0.2.30", pass: "pw"}))
		do(req{addr: owner, pass: "pw", cookie: cookie.Value})
		for i := range failedAuthOverall / failedAuthBurst {
			guess(t, do, fmt.Sprintf("198.51.100.%d", i+1), failedAuthBurst)
		}
		if code := do(req{addr: "203.0.113.7", pass: "pw"}).Code; code != http.StatusTooManyRequests {
			t.Errorf("new address after %d wrong passwords overall = %d, want 429", failedAuthOverall, code)
		}
		if code := do(req{addr: owner, pass: "pw"}).Code; code != http.StatusOK {
			t.Errorf("address that signed in before = %d, want 200", code)
		}
	})
}

// TestTerminalCookie pins the way in for a browser that sends no password with a
// WebSocket: the cookie from the page opens /ws, and nothing else.
func TestTerminalCookie(t *testing.T) {
	setup := func(t *testing.T, trusted ...netip.Prefix) func(path string, change func(*http.Request)) *httptest.ResponseRecorder {
		t.Helper()
		var ready health.Status
		ready.Set(true)
		cfg := config{username: "admin", password: masked.NewSecret("pw"), trustedProxies: func() []netip.Prefix { return trusted }}
		h := newTestHandler(t, cfg, &ready, nil)
		return func(path string, change func(*http.Request)) *httptest.ResponseRecorder {
			r := httptest.NewRequest(http.MethodGet, path, nil)
			change(r)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, r)
			return rec
		}
	}
	login := func(r *http.Request) { r.SetBasicAuth("admin", "pw") }
	cookieOf := func(rec *httptest.ResponseRecorder) *http.Cookie {
		for _, c := range rec.Result().Cookies() {
			if c.Name == terminalCookie {
				return c
			}
		}
		return nil
	}
	with := func(value string) func(*http.Request) {
		return func(r *http.Request) { r.AddCookie(&http.Cookie{Name: terminalCookie, Value: value}) }
	}

	t.Run("opens the terminal and nothing else", func(t *testing.T) {
		get := setup(t)
		for _, page := range []string{terminal.SessionsPath, terminal.SessionEventsPath} {
			c := cookieOf(get(page, login))
			if c == nil {
				t.Fatalf("logging in at %s set no cookie", page)
			}
			if c.Path != terminal.WSPath || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.MaxAge != 0 || !c.Expires.IsZero() {
				t.Errorf("cookie from %s = %+v, want Path=%s, HttpOnly, SameSite=Strict, ending with the browser", page, c, terminal.WSPath)
			}
			if code := get(terminal.WSPath, with(c.Value)).Code; code != http.StatusOK {
				t.Errorf("%s with the cookie from %s = %d, want it let through", terminal.WSPath, page, code)
			}
		}
		value := cookieOf(get(terminal.SessionsPath, login)).Value
		for _, path := range []string{"/", "/style.css", terminal.SessionsPath, terminal.SessionEventsPath, terminal.WSPath + "/x"} {
			if code := get(path, with(value)).Code; code != http.StatusUnauthorized {
				t.Errorf("GET %s with the cookie = %d, want 401", path, code)
			}
		}
	})

	t.Run("is not given out without the right password", func(t *testing.T) {
		get := setup(t)
		for name, change := range map[string]func(*http.Request){
			"no password":    func(*http.Request) {},
			"wrong password": func(r *http.Request) { r.SetBasicAuth("admin", "wrong") },
		} {
			if c := cookieOf(get(terminal.SessionsPath, change)); c != nil {
				t.Errorf("%s: got the cookie %v", name, c)
			}
		}
		for _, path := range []string{"/", "/style.css", terminal.SessionsPath + "X"} {
			if c := cookieOf(get(path, login)); c != nil {
				t.Errorf("%s, which a shared cache may keep, set the cookie %v", path, c)
			}
		}
	})

	t.Run("a forged or foreign one is refused", func(t *testing.T) {
		get := setup(t)
		good := cookieOf(get(terminal.SessionsPath, login)).Value
		until, mac, _ := strings.Cut(good, "/")
		for name, value := range map[string]string{
			"no signature":     until,
			"later end":        until + "0/" + mac,
			"other server run": cookieOf(setup(t)(terminal.SessionsPath, login)).Value,
			"empty":            "",
		} {
			if code := get(terminal.WSPath, with(value)).Code; code != http.StatusUnauthorized {
				t.Errorf("%s: %s = %d, want 401", name, terminal.WSPath, code)
			}
		}
		if code := get(terminal.WSPath, func(r *http.Request) { with(good)(r); r.SetBasicAuth("admin", "wrong") }).Code; code != http.StatusUnauthorized {
			t.Errorf("a wrong password beside a good cookie = %d, want 401", code)
		}
	})

	t.Run("the other cookie's signature does not count", func(t *testing.T) {
		gate, err := newBasicAuthGate("admin", masked.NewSecret("pw"), nil)
		if err != nil {
			t.Fatal(err)
		}
		until := strconv.FormatInt(time.Now().Add(time.Hour).Unix(), 10)
		for cookie, want := range map[string]bool{terminalCookie: true, knownBrowserCookie: false} {
			r := httptest.NewRequest(http.MethodGet, terminal.WSPath, nil)
			with(gate.seal(cookie, until))(r)
			if got := gate.mayOpenTerminal(r); got != want {
				t.Errorf("a value signed for %s opens the terminal = %v, want %v", cookie, got, want)
			}
		}
	})

	t.Run("no cache may keep an answer that carries it, a refusal included", func(t *testing.T) {
		get := setup(t)
		for name, change := range map[string]func(*http.Request){
			"answer": login,
			"refusal of a foreign page's write": func(r *http.Request) {
				login(r)
				r.Method = http.MethodPost
				r.Header.Set("Sec-Fetch-Site", "cross-site")
			},
		} {
			rec := get(terminal.SessionsPath, change)
			if cookieOf(rec) == nil || !strings.Contains(rec.Header().Get("Cache-Control"), "no-store") {
				t.Errorf("%s: status %d, cookie %v, Cache-Control %q, want the cookie with no-store",
					name, rec.Code, cookieOf(rec), rec.Header().Get("Cache-Control"))
			}
		}
	})

	t.Run("a planted cookie of the same name does not hide the good one", func(t *testing.T) {
		get := setup(t)
		good := cookieOf(get(terminal.SessionsPath, login)).Value
		if code := get(terminal.WSPath, func(r *http.Request) { with("planted")(r); with(good)(r) }).Code; code != http.StatusOK {
			t.Errorf("a planted cookie before the good one = %d, want 200", code)
		}
	})

	t.Run("two servers at one host name keep apart by port", func(t *testing.T) {
		get := setup(t)
		at := func(host string) func(*http.Request) {
			return func(r *http.Request) { login(r); r.Host = host }
		}
		names := map[string]string{}
		for _, host := range []string{"nas:7681", "nas:7682", "nas"} {
			for _, c := range get(terminal.SessionsPath, at(host)).Result().Cookies() {
				names[host] = c.Name
				for other, want := range map[string]int{host: http.StatusOK, "nas:9999": http.StatusUnauthorized} {
					code := get(terminal.WSPath, func(r *http.Request) {
						r.Host = other
						r.AddCookie(&http.Cookie{Name: c.Name, Value: c.Value})
					}).Code
					if code != want {
						t.Errorf("the cookie of %s at %s = %d, want %d", host, other, code, want)
					}
				}
			}
		}
		want := map[string]string{"nas:7681": terminalCookie + "_7681", "nas:7682": terminalCookie + "_7682", "nas": terminalCookie}
		if !maps.Equal(names, want) {
			t.Errorf("cookie names = %v, want %v", names, want)
		}
	})

	t.Run("ends after a week", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			get := setup(t)
			value := cookieOf(get(terminal.SessionsPath, login)).Value
			time.Sleep(7*24*time.Hour - time.Second)
			if code := get(terminal.WSPath, with(value)).Code; code != http.StatusOK {
				t.Errorf("a second before = %d, want 200", code)
			}
			time.Sleep(time.Second)
			if code := get(terminal.WSPath, with(value)).Code; code != http.StatusUnauthorized {
				t.Errorf("after a week = %d, want 401", code)
			}
		})
	})

	t.Run("stays on HTTPS behind an HTTPS proxy", func(t *testing.T) {
		get := setup(t, netip.MustParsePrefix("192.0.2.1/32"))
		for proto, want := range map[string]bool{"https": true, "http": false} {
			c := cookieOf(get(terminal.SessionsPath, func(r *http.Request) {
				login(r)
				r.RemoteAddr = "192.0.2.1:44444"
				r.Header.Set("X-Forwarded-For", "203.0.113.5")
				r.Header.Set("X-Forwarded-Proto", proto)
			}))
			if c == nil || c.Secure != want {
				t.Errorf("proxy over %s: cookie %v, want Secure=%v", proto, c, want)
			}
		}
	})
}

// TestFailedAuthThrottleInertWithoutPassword pins the inert mode. With no
// AUTH_PASSWORD this app is deliberately unauthenticated — there is no credential
// to fail — so the throttle must not exist: newHandler builds no gate, and
// Chain skips the nil entry. Any 429 here would be a
// regression that throttled the documented no-auth posture.
func TestFailedAuthThrottleInertWithoutPassword(t *testing.T) {
	var ready health.Status
	ready.Set(true)
	h := newTestHandler(t, config{}, &ready, nil)
	for i := range failedAuthBurst * 3 {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d with no AUTH_PASSWORD = %d, want 200 (the throttle must be absent, not merely lenient)",
				i+1, rec.Code)
		}
	}
	// Credentials nobody asked for are not a failed attempt either: with the
	// gate absent there is no verdict to count, so these must pass untouched.
	for i := range failedAuthBurst * 3 {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.SetBasicAuth("nobody", "whatever")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("unsolicited-credential request %d with no AUTH_PASSWORD = %d, want 200", i+1, rec.Code)
		}
	}
}

// TestCanonicalPaths pins the non-canonical-path refusal as httpserver's
// requests-and-responses.md "CanonicalPaths" states it: every route answers
// 400 non_canonical_path, never a redirect, to a path ServeMux would clean or
// one with a segment that percent-decodes to "." or "..", and passes a
// canonical path or an escaped alias of one. It runs directly below the Host
// check and above the /healthz login exemption.
func TestCanonicalPaths(t *testing.T) {
	var ready health.Status
	ready.Set(true)
	h := newTestHandler(t, config{}, &ready, nil)
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}

	t.Run("a dot, dot-dot or empty segment is refused on every route", func(t *testing.T) {
		for _, path := range []string{
			"//healthz",
			"/./healthz",
			"/anything/../healthz",
			"//api/sessions",
			"/api/./sessions",
			"/api/sessions/x/../events",
			"/api/sessions/%2e%2e",
			"/api/sessions/x/.%2E",
			"/%2e/healthz",
			"//",
			"/./index.html",
			"/x/../favicon.svg",
			"//ws",
		} {
			rec := get(path)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("GET %q = %d, want 400", path, rec.Code)
			}
			if body := rec.Body.String(); !strings.Contains(body, `"code":"non_canonical_path"`) {
				t.Errorf("GET %q body = %q, want the non_canonical_path envelope", path, body)
			}
			if loc := rec.Header().Get("Location"); loc != "" {
				t.Errorf("GET %q set Location %q, want a refusal, not a redirect", path, loc)
			}
		}
	})

	t.Run("a canonical path or an escaped alias of one passes", func(t *testing.T) {
		for path, want := range map[string]int{
			healthzPath:            http.StatusOK,
			"/heal%74hz":           http.StatusOK,
			"/":                    http.StatusOK,
			"/api/sessions":        http.StatusOK,
			"/api/sessions/events": http.StatusOK,
			"/api/sessions/abc123": http.StatusOK,
			"/healthz/":            http.StatusNotFound,
			"/index.html":          http.StatusMovedPermanently,
		} {
			if code := get(path).Code; code != want {
				t.Errorf("GET %q = %d, want %d", path, code, want)
			}
		}
	})

	t.Run("the refusal comes before the login check", func(t *testing.T) {
		var authReady health.Status
		authReady.Set(true)
		ah := newTestHandler(t, config{username: "admin", password: masked.NewSecret("pw")}, &authReady, nil)
		rec := httptest.NewRecorder()
		ah.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "//healthz", nil))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("unauthenticated GET //healthz = %d, want 400 (CanonicalPaths sits above the /healthz exemption)", rec.Code)
		}
		rec = httptest.NewRecorder()
		ah.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/heal%74hz", nil))
		if rec.Code != http.StatusOK {
			t.Errorf("unauthenticated GET /heal%%74hz = %d, want 200 (the same URI as /healthz, which needs no login)", rec.Code)
		}
	})

	t.Run("the Host check comes before the refusal", func(t *testing.T) {
		hh := newTestHandler(t, config{hostPolicy: hostPolicyFor(t, "term.example.com")}, &ready, nil)
		req := httptest.NewRequest(http.MethodGet, "http://attacker.evil:7681//healthz", nil)
		req.RemoteAddr = "192.168.1.50:44444"
		rec := httptest.NewRecorder()
		hh.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Errorf("GET //healthz on an unlisted Host = %d, want 403", rec.Code)
		}
	})
}

// TestAttentionIconVariantsAreServed pins the promise static/app.js makes by
// passing attentionIcons: true to the UI preset: the library swaps every
// link[rel=icon] to a status variant while a background session wants the
// user, deriving those URLs from a NAMING CONVENTION (inserting -input,
// -done or -alert after the `favicon` token) rather than a map it can
// validate — the generated assets live here. Breaking the promise shows a
// BLANK tab icon, not a missing dot, and this test catches a renamed icon first.
func TestAttentionIconVariantsAreServed(t *testing.T) {
	t.Parallel()

	indexHTML, err := staticFS.ReadFile("static/index.html")
	if err != nil {
		t.Fatalf("read embedded index.html: %v", err)
	}
	appJS, err := staticFS.ReadFile("static/app.js")
	if err != nil {
		t.Fatalf("read embedded app.js: %v", err)
	}

	// The app has to be ASKING for the variants, or the rest of this test would
	// pass just as well on a page that never swaps an icon.
	if !bytes.Contains(appJS, []byte("attentionIcons: true")) {
		t.Fatal("app.js no longer opts into attentionIcons; delete this test or restore the option")
	}

	iconHref := regexp.MustCompile(`<link\s+rel="icon"[^>]*href="([^"]+)"`)
	matches := iconHref.FindAllSubmatch(indexHTML, -1)
	// Guard the guard: a regexp that stopped matching would make every assertion
	// below vacuous and the test would pass on a page with no icons at all.
	if len(matches) < 3 {
		t.Fatalf("expected at least 3 rel=icon links in index.html, found %d", len(matches))
	}

	// Derived the same way the library derives them, so a passing test cannot be
	// reading a stale literal list. Go's RE2 has no lookahead, so the separator is
	// captured and put back rather than merely asserted.
	faviconToken := regexp.MustCompile(`(^|/)favicon([-.])`)
	for _, m := range matches {
		href := strings.TrimPrefix(string(m[1]), "/")
		if _, err := staticFS.ReadFile("static/" + href); err != nil {
			t.Errorf("base icon %q is linked but not embedded: %v", href, err)
			continue
		}
		for _, variant := range []string{"input", "done", "alert"} {
			name := faviconToken.ReplaceAllString(href, "${1}favicon-"+variant+"${2}")
			// An unchanged name means the convention did not apply to this href,
			// so the library would leave that link alone and its dot would
			// silently never appear.
			if name == href {
				t.Errorf("icon %q does not match the favicon naming convention, so no %s variant can be derived", href, variant)
				continue
			}
			if _, err := staticFS.ReadFile("static/" + name); err != nil {
				t.Errorf("attention variant %q is missing: %v", name, err)
			}
		}
	}
}

// Startup-stage attribution: every startup failure carries a stable stage value a
// log query or alert rule can key on.

func TestStageOf(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		err  error
		want string
	}{
		"nil error":                  {err: nil, want: stageUnknown},
		"unattributed error":         {err: errors.New("boom"), want: stageUnknown},
		"attributed":                 {err: atStage(stageListen, errors.New("boom")), want: stageListen},
		"attributed then re-wrapped": {err: fmt.Errorf("outer: %w", atStage(stageServe, errors.New("boom"))), want: stageServe},
		// The outermost attribution wins, which is what lets a caller re-attribute
		// a failure it has reinterpreted.
		"doubly attributed": {err: atStage(stageStatic, atStage(stageListen, errors.New("boom"))), want: stageStatic},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := stageOf(tc.err); got != tc.want {
				t.Errorf("stageOf() = %q, want %q", got, tc.want)
			}
		})
	}
}

// Attribution must not change what the operator reads: the wrapped text IS the
// hint, and a stage wrapper that prefixed or reworded it would defeat the
// consolidation it exists to make queryable.
func TestAtStagePreservesTheMessageAndTheChain(t *testing.T) {
	t.Parallel()
	inner := errors.New("mount target is a file")
	wrapped := fmt.Errorf("WORK_DIR is not a directory: %w", inner)
	got := atStage(stageConfig, wrapped)

	if got.Error() != wrapped.Error() {
		t.Errorf("Error() = %q, want the wrapped text unchanged %q", got.Error(), wrapped.Error())
	}
	if !errors.Is(got, inner) {
		t.Error("attribution broke the error chain; errors.Is no longer reaches the cause")
	}
}

// The stage values are the log surface, so they are pinned as literals here:
// renaming one is a breaking change to an operator's query and must fail a test
// rather than pass silently.
func TestStageValuesAreStable(t *testing.T) {
	t.Parallel()
	for got, want := range map[string]string{
		stageConfig:  "config",
		stageStatic:  "static",
		stageListen:  "listen",
		stageServe:   "serve",
		stageUnknown: "unknown",
	} {
		if got != want {
			t.Errorf("stage value = %q, want %q", got, want)
		}
	}
}

// TestTeardownAfterServeErrorRunsOnlyBeforeASignal pins that a serve error before
// any signal runs the session teardown once, with a grace deadline, and that it
// never runs after a signal, when Run has already torn down.
func TestTeardownAfterServeErrorRunsOnlyBeforeASignal(t *testing.T) {
	signalled, cancel := context.WithCancel(t.Context())
	cancel()
	for _, tc := range []struct {
		name string
		ctx  context.Context
		want int
	}{
		{"serve error before any signal", t.Context(), 1},
		{"after a signal Run already tore down", signalled, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runs := 0
			teardownAfterServeError(tc.ctx, func(tctx context.Context) {
				runs++
				if _, ok := tctx.Deadline(); !ok {
					t.Error("teardown context has no grace deadline")
				}
			})
			if runs != tc.want {
				t.Fatalf("teardown ran %d times, want %d", runs, tc.want)
			}
		})
	}
}

// TestRunReturnsAnAttributedConfigFailureInsteadOfExiting pins that a startup
// failure returns from run, attributed to its stage, rather than calling os.Exit
// past the pending defers (an os.Exit would kill the test binary). A regular
// file as WORK_DIR reaches the config failure before the server binds. Not
// parallel: t.Setenv forbids it, and run installs the process-global slog
// handler, which the swap restores.
func TestRunReturnsAnAttributedConfigFailureInsteadOfExiting(t *testing.T) {
	capture.SwapDefault(t, slog.Default())

	file := filepath.Join(t.TempDir(), "notadir")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	setServerEnv(t, map[string]string{"WORK_DIR": file})

	err := run()
	if err == nil {
		t.Fatal("run() = nil error, want error when WORK_DIR is a regular file")
	}
	if got := stageOf(err); got != stageConfig {
		t.Errorf("run() stage = %q, want %q", got, stageConfig)
	}
	// The operator hint rides inside the error, because main renders it once.
	if !strings.Contains(err.Error(), "not a directory") {
		t.Errorf("run() error = %q, want it to mention %q", err, "not a directory")
	}
}

// TestLoadConfigWorkDirNamesTheShapeItRejected pins that the work-dir failures keep
// distinct remedies: one message for all of them would tell an operator whose mount is
// present but cannot be entered to add a mount that is already there.
//
// The cannot-be-entered cases are skipped as root, which traverses a 0000 directory;
// TestCheckWorkDirRefusesADeniedSearch drives that refusal as root.
func TestLoadConfigWorkDirNamesTheShapeItRejected(t *testing.T) {
	absent := filepath.Join(t.TempDir(), "no-such-dir")

	regular := filepath.Join(t.TempDir(), "notadir")
	if err := os.WriteFile(regular, []byte("x"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	for name, tc := range map[string]struct {
		path string
		want string
		skip bool
	}{
		"absent":                   {path: absent, want: "does not exist"},
		"regular file":             {path: regular, want: "not a directory"},
		"parent cannot be entered": {path: unreadableChildPath(t), want: "cannot be entered", skip: os.Geteuid() == 0},
		// Stat succeeds through a searchable parent, so only an access check sees it.
		"mode 000 under a searchable parent": {path: lockedDir(t, 0o000), want: "cannot be entered", skip: os.Geteuid() == 0},
		"listable but not enterable":         {path: lockedDir(t, 0o400), want: "cannot be entered", skip: os.Geteuid() == 0},
	} {
		t.Run(name, func(t *testing.T) {
			if tc.skip {
				t.Skip("running as root: a 0000 directory is readable and traversable, so this case cannot fail closed")
			}
			setServerEnv(t, map[string]string{"WORK_DIR": tc.path})
			_, err := loadConfig()
			if err == nil {
				t.Fatalf("loadConfig() with WORK_DIR=%q = nil error, want an error", tc.path)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("loadConfig() with WORK_DIR=%q error = %q, want it to mention %q", tc.path, err, tc.want)
			}
			if strings.Contains(err.Error(), tc.path) {
				t.Errorf("loadConfig() error = %q carries the WORK_DIR value", err)
			}
		})
	}
}

// A terminal only needs to enter WORK_DIR, so a search-only directory must start.
func TestLoadConfigAcceptsASearchOnlyWorkDir(t *testing.T) {
	setServerEnv(t, map[string]string{"WORK_DIR": lockedDir(t, 0o100)})
	if _, err := loadConfig(); err != nil {
		t.Fatalf("loadConfig() with a mode-0100 WORK_DIR = %v, want nil", err)
	}
}

// unreadableChildPath returns a path whose PARENT denies traversal, so os.Stat fails with
// a permission error rather than fs.ErrNotExist.
func unreadableChildPath(t *testing.T) string {
	t.Helper()
	parent := filepath.Join(t.TempDir(), "locked")
	if err := os.Mkdir(parent, 0o700); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	child := filepath.Join(parent, "workdir")
	if err := os.Mkdir(child, 0o700); err != nil {
		t.Fatalf("Mkdir child: %v", err)
	}
	if err := os.Chmod(parent, 0o000); err != nil {
		t.Fatalf("Chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(parent, 0o700) })
	return child
}

// lockedDir returns a directory with mode perm inside a searchable parent.
func lockedDir(t *testing.T, perm os.FileMode) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "workdir")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	if err := os.Chmod(dir, perm); err != nil {
		t.Fatalf("Chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	return dir
}

// TestStaticCacheControl covers the policy FUNCTION's two branches. The wiring into
// httpserver.StaticHandler is pinned separately by TestStaticHandlerETagAndRevalidation,
// which asserts the non-font value on a served response and therefore fails if the
// WithStaticCacheControl option is dropped and the library default returns.
//
// The un-stamped cases are the load-bearing ones: they pin that dropping the
// fingerprint step costs a revalidation round trip rather than serving a stale face.
func TestStaticCacheControl(t *testing.T) {
	t.Parallel()
	const (
		fontPolicy  = "public, max-age=31536000, immutable"
		assetPolicy = "no-cache, must-revalidate"
	)
	for name, tc := range map[string]struct {
		asset string
		want  string
	}{
		"fingerprinted font":       {asset: "vendor/fonts/MonaspaceNeonNF-Regular.a1b2c3d4.woff2", want: fontPolicy},
		"un-stamped font":          {asset: "vendor/fonts/MonaspaceNeonNF-Regular.woff2", want: assetPolicy},
		"licence beside the fonts": {asset: "vendor/fonts/MonaspaceNeonNF-LICENSE", want: assetPolicy},
		"hash too short":           {asset: "vendor/fonts/mono.a1b2c3d.woff2", want: assetPolicy},
		"hash is not hex":          {asset: "vendor/fonts/mono.a1b2c3g4.woff2", want: assetPolicy},
		"hash is uppercase":        {asset: "vendor/fonts/mono.A1B2C3D4.woff2", want: assetPolicy},
		"stamped outside fonts":    {asset: "vendor/cplieger-web-terminal-ui/index.a1b2c3d4.js", want: assetPolicy},
		"index":                    {asset: "index.html", want: assetPolicy},
		"vendored js":              {asset: "vendor/cplieger-web-terminal-ui/index.js", want: assetPolicy},
		"font-like sibling":        {asset: "vendor/fonts-notes.txt", want: assetPolicy},
		"root of the tree":         {asset: "", want: assetPolicy},
		"icon beside the app":      {asset: "favicon.svg", want: assetPolicy},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := staticCacheControl(tc.asset); got != tc.want {
				t.Errorf("staticCacheControl(%q) = %q, want %q", tc.asset, got, tc.want)
			}
		})
	}
}

// TestSecurityHeadersCarryTheHardenedSet pins the three headers this app
// sets over httpserver's SecurityHeaders defaults. The terminal renders
// clickable OSC 8 hyperlinks straight out of arbitrary SESSION_CMD output,
// so a session can be induced to open an attacker page; COOP and the
// tightened Referrer-Policy make the vendored UI's
// rel="noopener noreferrer" independent of the Renovate-bumped UI pin.
// Dropping any one option leaves the response header-free or on httpserver's
// looser default, and no other test here would notice.
func TestSecurityHeadersCarryTheHardenedSet(t *testing.T) {
	var ready health.Status
	ready.Set(true)
	h := newTestHandler(t, config{}, &ready, nil)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	for header, want := range map[string]string{
		"Cross-Origin-Opener-Policy": "same-origin",
		"Referrer-Policy":            "same-origin",
		"Permissions-Policy":         "camera=(), microphone=(), geolocation=()",
		"X-Content-Type-Options":     "nosniff",
		"X-Frame-Options":            "DENY",
	} {
		if got := rec.Header().Get(header); got != want {
			t.Errorf("GET / header %s = %q, want %q", header, got, want)
		}
	}
}

// TestWSAttachLogIsWiredIntoTheChain pins terminal.AttachLog's PLACE in
// newHandler, which the engine's own tests cannot: dropping the entry from
// httpserver.Chain, or moving it inside a gate, would leave them green and
// the audit record gone. A /ws attach the host gate, the failed-auth throttle
// or basicAuth refuses must still leave a record, since a rebinding probe or a
// guessed password against a PTY is exactly the event an operator needs
// afterwards. Not parallel: swaps the process-global slog handler.
func TestWSAttachLogIsWiredIntoTheChain(t *testing.T) {
	// The engine's attach line message, what an operator's log query matches.
	const attachMsg = "terminal attach attempt"
	for name, tc := range map[string]struct {
		host     string
		password string
		attempts int
		want     int
	}{
		"host gate refuses": {host: "attacker.example.net", attempts: 1, want: http.StatusForbidden},
		"basicAuth refuses": {host: "term.example.com", attempts: 1, want: http.StatusUnauthorized},
		"throttle refuses": {
			host: "term.example.com", password: "wrong",
			attempts: failedAuthBurst + 1, want: http.StatusTooManyRequests,
		},
	} {
		t.Run(name, func(t *testing.T) {
			var buf bytes.Buffer
			capture.SwapDefault(t, slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})))

			var ready health.Status
			ready.Set(true)
			cfg := config{
				username:       "admin",
				password:       masked.NewSecret("pw"),
				hostPolicy:     hostPolicyFor(t, "term.example.com"),
				trustedProxies: trusting("192.0.2.1/32"), // httptest's RemoteAddr
			}
			h := newTestHandler(t, cfg, &ready, nil)

			var rec *httptest.ResponseRecorder
			for range tc.attempts {
				buf.Reset()
				req := httptest.NewRequest(http.MethodGet, terminal.WSPath+"?session=deadbeefdeadbeef", nil)
				req.Host = tc.host
				req.Header.Set("Upgrade", "websocket")
				req.Header.Set("Connection", "Upgrade")
				req.Header.Set("X-Forwarded-For", "203.0.113.9")
				if tc.password != "" {
					req.SetBasicAuth("admin", tc.password)
				}
				rec = httptest.NewRecorder()
				h.ServeHTTP(rec, req)
			}

			if rec.Code != tc.want {
				t.Fatalf("GET %s on host %s, attempt %d = %d, want %d", terminal.WSPath, tc.host, tc.attempts, rec.Code, tc.want)
			}
			var line string
			for l := range strings.Lines(buf.String()) {
				if strings.Contains(l, attachMsg) {
					line = l
				}
			}
			if line == "" {
				t.Fatalf("a refused /ws attach left no %q record; terminal.AttachLog must sit OUTSIDE the host gate and basicAuth (log: %s)", attachMsg, buf.String())
			}
			if !strings.Contains(line, "client_ip=203.0.113.9") {
				t.Errorf("attach line = %q, want client_ip resolved through TRUSTED_PROXIES, which only this chain supplies", line)
			}
			if strings.Contains(line, `request_id=""`) {
				t.Errorf("attach line = %q, want Logging's request id; terminal.AttachLog must sit inside httpserver.Logging", line)
			}
		})
	}
}

// TestCanonicalPathsRefusalEnvelope pins what the refusal BODY carries, which the
// status-code rows do not reach.
//
// Two properties. A refused control-plane call must correlate with its access-log line,
// so the envelope carries a request id. And the refusal must not echo the caller's own
// request target back: net/http accepts up to MaxHeaderBytes (1 MiB by default) of
// request line, so reflecting the path would turn a one-line refusal into a
// caller-sized response body, and the sender already has the value.
func TestCanonicalPathsRefusalEnvelope(t *testing.T) {
	var ready health.Status
	ready.Set(true)
	h := newTestHandler(t, config{}, &ready, nil)

	// A distinctive, long, obviously-attacker-chosen segment: if any part of the request
	// target is reflected, this is what shows up.
	const marker = "zzmarkerzz-0123456789abcdef"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "//api/sessions/"+marker, nil))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("GET //api/sessions/%s = %d, want 400", marker, rec.Code)
	}
	var envelope httpserver.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("refusal body is not a httpserver.ErrorResponse: %v (body: %s)", err, rec.Body.String())
	}
	if envelope.Code != "non_canonical_path" {
		t.Errorf("refusal code = %q, want %q", envelope.Code, "non_canonical_path")
	}
	// The fixed message requests-and-responses.md "CanonicalPaths" names.
	if want := "request path is not canonical"; envelope.Message != want {
		t.Errorf("refusal message = %q, want %q", envelope.Message, want)
	}
	if envelope.RequestID == "" {
		t.Error("refusal carries no request_id; a refused call must correlate with its access-log line")
	}
	if strings.Contains(rec.Body.String(), marker) {
		t.Errorf("refusal body echoes the caller's request target: %s", rec.Body.String())
	}
}

// TestCanonicalPathsRefuseTheSideEffect pins the refusal on a write that has
// one: POST /api/sessions forks a PTY, so a non-canonical spelling must not
// reach the session handler. The zero-hit assertion means "refused" only
// because the canonical spelling is shown to reach the stub in the same test.
func TestCanonicalPathsRefuseTheSideEffect(t *testing.T) {
	var ready health.Status
	ready.Set(true)
	var restHit atomic.Bool
	h, err := newHandler(&config{}, terminal.SessionHandlers{WS: stubHandler{}, REST: stubHandler{hit: &restHit}, Events: stubHandler{}}, &ready)
	if err != nil {
		t.Fatalf("newHandler() error: %v", err)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, pageRequest(http.MethodPost, "//api/sessions", nil))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("POST //api/sessions = %d, want 400", rec.Code)
	}
	if restHit.Load() {
		t.Error("POST //api/sessions reached the session REST handler; the refusal must come before the side effect")
	}
	if loc := rec.Header().Get("Location"); loc != "" {
		t.Errorf("POST //api/sessions carries Location %q; a redirect is a success status to a client without -L", loc)
	}

	// The canonical spelling still creates: the zero above is a refusal, not an
	// unreachable route.
	restHit.Store(false)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, pageRequest(http.MethodPost, terminal.SessionsPath, nil))
	if !restHit.Load() {
		t.Errorf("POST %s did not reach the session REST handler (status %d); a canonical request must pass", terminal.SessionsPath, rec.Code)
	}
}

// TestSetupLoggingInstallsTheLevelAndWarnsByNameOnly pins both halves of
// the LOG_LEVEL contract: the level must actually be INSTALLED (a parse
// whose result is dropped is invisible today), and the unparseable warning
// must name the KEY and carry no copy of the VALUE, since a compose
// interpolation mistake is what puts a credential on this key (CWE-532).
// Not parallel: replaces the process-global logger, and t.Setenv forbids
// it anyway.
func TestSetupLoggingInstallsTheLevelAndWarnsByNameOnly(t *testing.T) {
	// A value shaped like a credential, so a regression prints something unmistakable.
	const secretish = "not-a-real-credential-BBBBBBBBBBBB"
	for name, tc := range map[string]struct {
		value     string
		wantLevel slog.Level
		wantWarn  bool
	}{
		"debug":            {value: "debug", wantLevel: slog.LevelDebug, wantWarn: false},
		"warn":             {value: "warn", wantLevel: slog.LevelWarn, wantWarn: false},
		"unset":            {value: "", wantLevel: slog.LevelInfo, wantWarn: false},
		"secret-shaped":    {value: secretish, wantLevel: slog.LevelInfo, wantWarn: true},
		"ordinary garbage": {value: "verbose", wantLevel: slog.LevelInfo, wantWarn: true},
	} {
		t.Run(name, func(t *testing.T) {
			capture.SwapDefault(t, slog.Default())
			t.Setenv("LOG_LEVEL", tc.value)

			// setupLogging installs its own handler over slogx, so capture by swapping the
			// default afterwards would lose the warning. Redirect stderr instead.
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatalf("os.Pipe: %v", err)
			}
			realStderr := os.Stderr
			os.Stderr = w
			setupLogging()
			installed := slog.Default()
			os.Stderr = realStderr
			_ = w.Close()
			out, err := io.ReadAll(r)
			if err != nil {
				t.Fatalf("read captured stderr: %v", err)
			}
			_ = r.Close()

			if !installed.Enabled(t.Context(), tc.wantLevel) {
				t.Errorf("LOG_LEVEL=%q: installed logger is not enabled at %v; the parsed level was dropped", tc.value, tc.wantLevel)
			}
			// One level below the boundary must be off, or "enabled" proves nothing.
			if tc.wantLevel > slog.LevelDebug && installed.Enabled(t.Context(), tc.wantLevel-4) {
				t.Errorf("LOG_LEVEL=%q: installed logger is enabled BELOW %v, so the level is not in force", tc.value, tc.wantLevel)
			}

			warned := strings.Contains(string(out), "unparseable LOG_LEVEL")
			if warned != tc.wantWarn {
				t.Errorf("LOG_LEVEL=%q: warned = %v, want %v (stderr: %s)", tc.value, warned, tc.wantWarn, out)
			}
			if tc.value != "" && strings.Contains(string(out), tc.value) {
				t.Errorf("LOG_LEVEL=%q: the rejected value reached the log: %s", tc.value, out)
			}
		})
	}
}

// pageRequest is httptest.NewRequest as the page's own fetch sends it to an
// https or loopback address, with Sec-Fetch-Site: same-origin, which passes
// crossOrigin on any host.
func pageRequest(method, target string, body io.Reader) *http.Request {
	req := httptest.NewRequest(method, target, body)
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	return req
}

// TestCrossOriginChecksEveryWrite pins the write gate through the real chain.
// A browser sends no Sec-Fetch-Site over plain HTTP to a LAN address, so such a
// write passes only when its Origin is its own origin on a Host ALLOWED_HOSTS
// lists. An unset list refuses every non-loopback Host at the host gate, reads and
// Sec-Fetch-Site: same-origin writes included, and Sec-Fetch-Site: same-origin
// passes on a loopback Host the list leaves out. Each pass is asserted beside the refusals, since a layer that refused
// everything would satisfy them alone.
func TestCrossOriginChecksEveryWrite(t *testing.T) {
	setServerEnv(t, nil)
	unset, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig() error: %v", err)
	}
	listed := hostPolicyFor(t, "term.example.com", "192.168.1.5")
	for _, tc := range []struct {
		name     string
		policy   *httpserver.HostPolicy
		host     string
		remote   string
		origin   string
		site     string
		wantCode errcode.Code // "" means the write reaches the REST handler
	}{
		{name: "own origin on a listed name", policy: listed, host: "term.example.com:7681", origin: "http://term.example.com:7681"},
		{name: "own origin on a listed IP", policy: listed, host: "192.168.1.5:7681", origin: "http://192.168.1.5:7681"},
		{name: "own origin with ALLOWED_HOSTS unset", policy: unset.hostPolicy, host: "192.168.1.5:7681", origin: "http://192.168.1.5:7681", wantCode: "host_not_allowed"},
		// The host gate admits a loopback peer naming localhost unlisted, so
		// this write reaches crossOrigin with a Host the list does not name.
		{name: "own origin on an unlisted host", policy: listed, host: "localhost:7681", remote: "127.0.0.1:50000", origin: "http://localhost:7681", wantCode: "cross_origin_refused"},
		{name: "own origin on an unlisted LAN host", policy: listed, host: "192.168.1.9:7681", origin: "http://192.168.1.9:7681", wantCode: "host_not_allowed"},
		{name: "own origin over https on a plain-HTTP request", policy: listed, host: "term.example.com:7681", origin: "https://term.example.com:7681", wantCode: "cross_origin_refused"},
		{name: "same-origin fetch metadata with ALLOWED_HOSTS unset", policy: unset.hostPolicy, host: "192.168.1.5:7681", origin: "http://192.168.1.5:7681", site: "same-origin", wantCode: "host_not_allowed"},
		{name: "same-origin fetch metadata on an unlisted loopback host", policy: listed, host: "localhost:7681", remote: "127.0.0.1:50000", origin: "http://localhost:7681", site: "same-origin"},
		{name: "cross-site fetch metadata", policy: listed, host: "term.example.com:7681", origin: "https://attacker.example.net", site: "cross-site", wantCode: "cross_origin_refused"},
		{name: "cross-site origin without fetch metadata", policy: listed, host: "term.example.com:7681", origin: "http://attacker.example.net", wantCode: "cross_origin_refused"},
		{name: "no origin and no fetch metadata", policy: listed, host: "term.example.com:7681", wantCode: "cross_origin_refused"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ready health.Status
			ready.Set(true)
			var restHit atomic.Bool
			h, err := newHandler(&config{hostPolicy: tc.policy}, terminal.SessionHandlers{WS: stubHandler{}, REST: stubHandler{hit: &restHit}, Events: stubHandler{}}, &ready)
			if err != nil {
				t.Fatalf("newHandler() error: %v", err)
			}
			req := httptest.NewRequest(http.MethodPost, "http://"+tc.host+terminal.SessionsPath, nil)
			if tc.remote != "" {
				req.RemoteAddr = tc.remote
			}
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if tc.site != "" {
				req.Header.Set("Sec-Fetch-Site", tc.site)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if tc.wantCode == "" {
				if !restHit.Load() {
					t.Errorf("POST %s = %d (body %q), want it to reach the REST handler", terminal.SessionsPath, rec.Code, rec.Body.String())
				}
				return
			}
			if restHit.Load() {
				t.Errorf("POST %s reached the REST handler, want it refused with %s", terminal.SessionsPath, tc.wantCode)
			}
			var envelope httpserver.ErrorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil || rec.Code != http.StatusForbidden || envelope.Code != tc.wantCode || envelope.RequestID == "" {
				t.Errorf("POST %s = %d %q, want 403 with the %s envelope and a request id", terminal.SessionsPath, rec.Code, rec.Body.String(), tc.wantCode)
			}
			if !strings.Contains(envelope.Remediation, "ALLOWED_HOSTS") {
				t.Errorf("refusal remediation = %q, want it to name ALLOWED_HOSTS", envelope.Remediation)
			}
		})
	}
}

func TestCrossOriginChecksWebSockets(t *testing.T) {
	listed := hostPolicyFor(t, "term.example.com")
	for _, tc := range []struct {
		name, origin, site string
		refused            bool
	}{
		{name: "own page over plain HTTP", origin: "http://term.example.com:7681"},
		{name: "own page behind a proxy with TLS", origin: "https://term.example.com:7681"},
		{name: "a script that says so", site: "same-origin"},
		{name: "another site", origin: "https://attacker.example.net", site: "cross-site", refused: true},
		{name: "another site over plain HTTP", origin: "http://attacker.example.net", refused: true},
		{name: "a script that names nothing", refused: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ready health.Status
			ready.Set(true)
			var hit atomic.Bool
			h, err := newHandler(&config{hostPolicy: listed}, terminal.SessionHandlers{WS: stubHandler{hit: &hit}, REST: stubHandler{}, Events: stubHandler{}}, &ready)
			if err != nil {
				t.Fatalf("newHandler() error: %v", err)
			}
			req := httptest.NewRequest(http.MethodGet, "http://term.example.com:7681"+terminal.WSPath, http.NoBody)
			req.Header.Set("Connection", "Upgrade")
			req.Header.Set("Upgrade", "websocket")
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if tc.site != "" {
				req.Header.Set("Sec-Fetch-Site", tc.site)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			var env httpserver.ErrorResponse
			_ = json.Unmarshal(rec.Body.Bytes(), &env)
			if hit.Load() == tc.refused || tc.refused && (rec.Code != http.StatusForbidden || env.Code != "cross_origin_refused") {
				t.Errorf("answered %d %q, reached the terminal %t, want refused %t", rec.Code, rec.Body.String(), hit.Load(), tc.refused)
			}
		})
	}
}

// TestNoDiagnosticRoutesOnThisSurface pins the route table's shape. The engine's mount
// contract is that only its documented set appears, and this app adds exactly /healthz and
// the static root, so no profiling or engine-internal path may answer on what is an
// unauthenticated remote shell by default.
//
// The assertion is the POSITIVE observable — the probe resolves to the static catch-all —
// because ServeMux reports a SUBTREE registration by its own pattern: a handler registered
// at "/debug/" answers /debug/pprof while a pattern comparison still reads as a miss.
func TestNoDiagnosticRoutesOnThisSurface(t *testing.T) {
	var ready health.Status
	ready.Set(true)
	h := newTestHandler(t, config{}, &ready, nil)

	for _, path := range []string{
		"/debug/pprof/", "/debug/pprof/cmdline", "/debug/vars", "/metrics",
		"/api/tools", "/api/health", "/api/kiro-cli/rescan",
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		// The static handler owns "/", so an unregistered path is its 404 — never a 200
		// from a diagnostic handler, and never a 405 from one that exists.
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404: something is answering on a path this surface must not expose", path, rec.Code)
		}
	}
}

// TestSessionSurfaceIsNeverCacheable pins that every response on the
// session surface refuses storage: the id in a session URL is the /ws
// attach capability, so a cached response — or a cached 404 whose KEY
// carries the id — leaves it readable from a shared cache after the
// session is gone. The header comes from the libraries (go/health's
// CheckHandler, the engine's own no-store wrapper), so this is a
// synchronizing check against them: a library regression or a consumer
// override fails here on the bump PR.
func TestSessionSurfaceIsNeverCacheable(t *testing.T) {
	var ready health.Status
	ready.Set(true)
	h, err := newHandler(&config{}, terminal.SessionHandlers{
		WS: stubHandler{},
		REST: terminal.NewSessionManager(
			func(terminal.SessionID) *terminal.Handler { return terminal.NewHandler([]string{"/bin/true"}) },
		).RESTHandler(),
		Events: stubHandler{},
	}, &ready)
	if err != nil {
		t.Fatalf("newHandler() error: %v", err)
	}

	for _, tc := range []struct{ method, path string }{
		{http.MethodGet, healthzPath},
		{http.MethodGet, terminal.SessionsPath},
		{http.MethodGet, terminal.SessionsPath + "/does-not-exist"},
		{http.MethodDelete, terminal.SessionsPath + "/does-not-exist"},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, pageRequest(tc.method, tc.path, nil))
		cc := rec.Header().Get("Cache-Control")
		if !strings.Contains(cc, "no-store") {
			t.Errorf("%s %s (status %d) Cache-Control = %q, want it to carry no-store: the session id is an attach capability", tc.method, tc.path, rec.Code, cc)
		}
	}
}

// TestLoadConfigReadsAuthPasswordAsASecret pins AUTH_PASSWORD's channels: unset
// means no login, AUTH_PASSWORD_FILE wins over the variable, and the loaded
// password never prints.
func TestLoadConfigReadsAuthPasswordAsASecret(t *testing.T) {
	setServerEnv(t, nil)
	cfg, err := loadConfig()
	if err != nil || !cfg.password.IsZero() {
		t.Fatalf("unset AUTH_PASSWORD: loadConfig() = (%v, %v), want no password and no error", cfg.password.IsZero(), err)
	}
	file := filepath.Join(t.TempDir(), "password")
	if err := os.WriteFile(file, []byte("from-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AUTH_PASSWORD", "from-env")
	t.Setenv("AUTH_PASSWORD_FILE", file)
	cfg, err = loadConfig()
	if err != nil {
		t.Fatalf("loadConfig() with AUTH_PASSWORD_FILE: %v", err)
	}
	if got := cfg.password.Reveal(); got != "from-file" {
		t.Errorf("password = %q, want the file's content without its line ending", got)
	}
	if s := fmt.Sprint(cfg.password); strings.Contains(s, "from-file") {
		t.Errorf("fmt prints the password: %q", s)
	}
}

// TestLoadConfigRefusesABlankAuthPasswordFilePath pins that an AUTH_PASSWORD_FILE
// set to the empty string stops the start, with or without AUTH_PASSWORD: a
// compose interpolation that blanked the path must neither fall back to the
// variable nor start without a login, and the error never carries the password.
func TestLoadConfigRefusesABlankAuthPasswordFilePath(t *testing.T) {
	for _, tc := range []struct {
		name     string
		password string
	}{
		{name: "no AUTH_PASSWORD"},
		{name: "AUTH_PASSWORD set", password: "test-password-7f3a"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			over := map[string]string{"AUTH_PASSWORD_FILE": ""}
			if tc.password != "" {
				over["AUTH_PASSWORD"] = tc.password
			}
			setServerEnv(t, over)
			_, err := loadConfig()
			if err == nil {
				t.Fatal("loadConfig() accepted a blank AUTH_PASSWORD_FILE")
			}
			msg := err.Error()
			if !strings.Contains(msg, "AUTH_PASSWORD_FILE") || !strings.Contains(msg, "blank") {
				t.Errorf("error = %q, want it to name AUTH_PASSWORD_FILE and the blank path", msg)
			}
			if tc.password != "" && strings.Contains(msg, tc.password) {
				t.Errorf("error = %q carries the password", msg)
			}
		})
	}
}

// TestLoadConfigRefusesABlankAuthPassword: a blank AUTH_PASSWORD (empty, or
// only White_Space or Default_Ignorable_Code_Point characters), such as the
// empty string a compose interpolation of an unset variable leaves, must stop
// the start, not turn the login off or run behind a password nobody can type.
func TestLoadConfigRefusesABlankAuthPassword(t *testing.T) {
	for name, value := range map[string]string{
		"empty":         "",
		"spaces":        "   ",
		"tab and break": "\t\n",
		"hangul filler": "\u3164",
	} {
		t.Run(name, func(t *testing.T) {
			setServerEnv(t, map[string]string{"AUTH_PASSWORD": value})
			_, err := loadConfig()
			if !errors.Is(err, envx.ErrBlankSecret) {
				t.Fatalf("loadConfig() with AUTH_PASSWORD=%q = %v, want envx.ErrBlankSecret", value, err)
			}
			if msg := err.Error(); !regexp.MustCompile(`\bAUTH_PASSWORD\b`).MatchString(msg) {
				t.Errorf("error = %q, want it to name AUTH_PASSWORD", msg)
			}
		})
	}
}

// TestLoadConfigRefusesABlankAuthPasswordFileContent: a password file whose
// content is blank, such as a secret mounted before it was written, stops the
// start even beside a usable AUTH_PASSWORD, and the error names the file
// setting but carries neither value.
func TestLoadConfigRefusesABlankAuthPasswordFileContent(t *testing.T) {
	const inline = "test-password-7f3a"
	for name, content := range map[string]string{
		"empty":         "",
		"line break":    "  \n",
		"hangul filler": "\u3164\n",
	} {
		t.Run(name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "password")
			if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			setServerEnv(t, map[string]string{"AUTH_PASSWORD": inline, "AUTH_PASSWORD_FILE": file})
			_, err := loadConfig()
			if !errors.Is(err, envx.ErrBlankSecret) {
				t.Fatalf("loadConfig() with a blank password file = %v, want envx.ErrBlankSecret", err)
			}
			msg := err.Error()
			if !strings.Contains(msg, "AUTH_PASSWORD_FILE") {
				t.Errorf("error = %q, want it to name AUTH_PASSWORD_FILE", msg)
			}
			if strings.Contains(msg, inline) || (strings.TrimSpace(content) != "" && strings.Contains(msg, strings.TrimSpace(content))) {
				t.Errorf("error = %q carries a password value", msg)
			}
		})
	}
}

// TestLoadConfigWiresTheLogin pins the path from the settings to the gate: the
// handler built from loadConfig challenges a request without credentials,
// takes the configured user name with the password from whichever setting
// wins, and refuses the inline password when AUTH_PASSWORD_FILE is set.
func TestLoadConfigWiresTheLogin(t *testing.T) {
	file := filepath.Join(t.TempDir(), "password")
	if err := os.WriteFile(file, []byte("from-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	type try struct {
		user, pass string // user "" sends no credentials
		want       int
	}
	for _, tc := range []struct {
		name  string
		env   map[string]string
		tries []try
	}{
		{"no password", map[string]string{}, []try{{"", "", http.StatusOK}}},
		{"inline password and user name", map[string]string{"AUTH_PASSWORD": "from-env", "AUTH_USERNAME": "ops"}, []try{
			{"", "", http.StatusUnauthorized},
			{"ops", "from-env", http.StatusOK},
			{"admin", "from-env", http.StatusUnauthorized},
		}},
		{"the file wins", map[string]string{"AUTH_PASSWORD": "from-env", "AUTH_PASSWORD_FILE": file}, []try{
			{"", "", http.StatusUnauthorized},
			{"admin", "from-file", http.StatusOK},
			{"admin", "from-env", http.StatusUnauthorized},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := map[string]string{"ALLOWED_HOSTS": "term.example.com"}
			maps.Copy(env, tc.env)
			setServerEnv(t, env)
			cfg, err := loadConfig()
			if err != nil {
				t.Fatalf("loadConfig(): %v", err)
			}
			var ready health.Status
			ready.Set(true)
			h := newTestHandler(t, cfg, &ready, nil)
			for _, tr := range tc.tries {
				req := httptest.NewRequest(http.MethodGet, "http://term.example.com:7681/", nil)
				req.RemoteAddr = "192.168.1.50:44444"
				if tr.user != "" {
					req.SetBasicAuth(tr.user, tr.pass)
				}
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				if rec.Code != tr.want {
					t.Errorf("GET / as %q = %d, want %d", tr.user, rec.Code, tr.want)
				}
			}
		})
	}
}
