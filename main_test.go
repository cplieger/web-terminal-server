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

	"github.com/cplieger/go/health/v2"
	"github.com/cplieger/go/httpserver"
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
// values at test end.
func setServerEnv(t *testing.T, over map[string]string) {
	t.Helper()
	for _, k := range []string{
		"LISTEN_ADDR", "SESSION_CMD", "WORK_DIR", "SCROLLBACK",
		"AUTH_USERNAME", "AUTH_PASSWORD", "IDLE_TIMEOUT", "TRUSTED_PROXIES",
		"ALLOWED_HOSTS", "PERSIST_SCROLLBACK", "LOG_LEVEL",
	} {
		t.Setenv(k, "")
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
	if cfg.password != "" {
		t.Errorf("password = %q, want empty", cfg.password)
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
// shape only (CWE-532) — the same rule LOG_LEVEL and envx's BoolStrict
// follow. The out-of-range cases are the exception (those values PARSED,
// so naming the number/duration is actionable); the duration case also
// pins %q on time.Duration rendering a rune literal (int64 underneath).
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
		{"below-min int names the parsed number", map[string]string{"SCROLLBACK": "-5"}, "got -5", `"-5"`},
		{"unparseable duration names the key only", map[string]string{"IDLE_TIMEOUT": " 5x "}, "IDLE_TIMEOUT must be a non-negative Go duration", "5x"},
		{"unparseable duration never leaks a secret-shaped value", map[string]string{"IDLE_TIMEOUT": secretish}, "IDLE_TIMEOUT must be a non-negative Go duration", secretish},
		{"negative duration names the parsed duration", map[string]string{"IDLE_TIMEOUT": "-5s"}, `"-5s"`, ""},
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
}

// TestLoadConfigScrollbackHonoursDeepValues pins that there is no upper bound to
// trip over: an operator asking for far more history than any session will reach
// is how this family spells "never truncate", and the engine's ring allocates
// only what it fills, so the number costs nothing until it is used.
func TestLoadConfigScrollbackHonoursDeepValues(t *testing.T) {
	const deep = 50_000_000
	setServerEnv(t, map[string]string{"SCROLLBACK": strconv.Itoa(deep)})
	cfg, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig() error: %v", err)
	}
	if cfg.scrollback == nil || *cfg.scrollback != deep {
		t.Errorf("scrollback = %v, want %d honoured as given", cfg.scrollback, deep)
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
		{"whitespace-only password on exposed addr", "0.0.0.0:7681", "   ", true},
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
			capture.SwapDefault(t, slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn})))

			warnIfExposed(tc.addr, tc.pass)

			gotWarn := buf.Len() > 0
			if gotWarn != tc.wantWarn {
				t.Errorf("warnIfExposed(addr=%q, passwordSet=%t) warned=%v, want %v (log=%q)",
					tc.addr, tc.pass != "", gotWarn, tc.wantWarn, buf.String())
			}
		})
	}
}

// basicAuthRequest drives a request through basicAuth with the given
// credentials and returns the response recorder. A nil creds pair sends no
// Authorization header.
func basicAuthRequest(user, pass string, creds *[2]string) *httptest.ResponseRecorder {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("inner"))
	})
	gate, err := newBasicAuthGate(user, pass, nil)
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

	t.Run("no credentials -> 401 with challenge", func(t *testing.T) {
		rec := basicAuthRequest(user, pass, nil)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
		if got := rec.Header().Get("WWW-Authenticate"); got == "" {
			t.Error("missing WWW-Authenticate challenge header on 401")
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
		{"unterminated style block", fstest.MapFS{
			"index.html": &fstest.MapFile{Data: []byte(`<html><script type="importmap">{}</script><style>body{margin:0}`)},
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
				h.ServeHTTP(rec, httptest.NewRequest(method, healthzPath, nil))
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
	cfg := config{username: "admin", password: "pw"}
	get := func(h http.Handler, method, path string, creds *[2]string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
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
		// A fresh handler per request: each refusal draws a failed-login token, and
		// the list is longer than the burst.
		fresh := func() http.Handler { return newTestHandler(t, cfg, &ready, nil) }
		for _, path := range []string{
			"/", "/index.html", "/style.css", "/ws", "/ws?session=abc",
			terminal.SessionsPath, terminal.SessionsPath + "/events", terminal.SessionsPath + "/abc",
			"/healthz/", "//healthz", "/healthz/x",
		} {
			rec := get(fresh(), http.MethodGet, path, nil)
			if rec.Code != http.StatusUnauthorized {
				t.Errorf("unauthenticated GET %s = %d, want 401", path, rec.Code)
			}
			if rec.Header().Get("WWW-Authenticate") == "" {
				t.Errorf("unauthenticated GET %s carries no Basic challenge", path)
			}
		}
		if code := get(fresh(), http.MethodPost, terminal.SessionsPath, nil).Code; code != http.StatusUnauthorized {
			t.Errorf("unauthenticated POST %s = %d, want 401", terminal.SessionsPath, code)
		}
		if code := get(fresh(), http.MethodGet, "/", &[2]string{"admin", "pw"}).Code; code != http.StatusOK {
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
		h := newTestHandler(t, config{username: "admin", password: "pw", hostPolicy: hostPolicyFor(t, "term.example.com")}, &ready, nil)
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

// TestLoadConfigTrustedProxies covers TRUSTED_PROXIES parsing via the shared
// httpserver.ParseCIDRs helper and its threading onto cfg.trustedProxies (consumed
// by httpserver.WithClientIP in newHandler). Three contracts: unset yields nil (so
// ClientIP ignores X-Forwarded-For and logs the spoof-proof socket peer), a
// valid CIDR + bare-IP mix is parsed into containment-correct prefixes, and a
// malformed entry is warned (by count only) and skipped while the valid subset is kept —
// startup is never aborted. These cases mutate the process-global default logger
// and env, so they run serially (no t.Parallel).
func TestLoadConfigTrustedProxies(t *testing.T) {
	t.Run("unset yields nil (socket-peer default)", func(t *testing.T) {
		setServerEnv(t, nil)
		cfg, err := loadConfig()
		if err != nil {
			t.Fatalf("loadConfig() error: %v", err)
		}
		if cfg.trustedProxies != nil {
			t.Errorf("trustedProxies = %v, want nil when TRUSTED_PROXIES is unset", cfg.trustedProxies)
		}
	})

	t.Run("empty string yields nil", func(t *testing.T) {
		setServerEnv(t, map[string]string{"TRUSTED_PROXIES": "   "})
		cfg, err := loadConfig()
		if err != nil {
			t.Fatalf("loadConfig() error: %v", err)
		}
		if cfg.trustedProxies != nil {
			t.Errorf("trustedProxies = %v, want nil for a blank TRUSTED_PROXIES", cfg.trustedProxies)
		}
	})

	t.Run("valid CIDR and bare-IP mix parsed", func(t *testing.T) {
		setServerEnv(t, map[string]string{"TRUSTED_PROXIES": "10.0.0.0/8, 192.168.1.5 , ::1"})
		cfg, err := loadConfig()
		if err != nil {
			t.Fatalf("loadConfig() error: %v", err)
		}
		if len(cfg.trustedProxies) != 3 {
			t.Fatalf("trustedProxies len = %d, want 3 (%v)", len(cfg.trustedProxies), cfg.trustedProxies)
		}
		// The CIDR contains its range; the bare IP became a single-host prefix.
		for _, c := range []struct {
			ip   string
			want bool
		}{
			{"10.255.0.1", true},   // inside 10.0.0.0/8
			{"192.168.1.5", true},  // the bare host itself
			{"192.168.1.6", false}, // a neighbor of the bare host is NOT trusted
			{"172.16.0.1", false},  // outside every entry
		} {
			if got := trustedContains(cfg.trustedProxies, c.ip); got != c.want {
				t.Errorf("trustedProxies contains %s = %v, want %v", c.ip, got, c.want)
			}
		}
	})

	t.Run("malformed entries are warned and skipped, valid subset kept", func(t *testing.T) {
		var buf bytes.Buffer
		capture.SwapDefault(t, slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn})))

		setServerEnv(t, map[string]string{"TRUSTED_PROXIES": "10.0.0.0/8, not-an-ip, 999.999.999.999"})
		cfg, err := loadConfig()
		if err != nil {
			t.Fatalf("loadConfig() error: %v", err)
		}
		// Startup is not aborted; only the one valid CIDR is kept.
		if len(cfg.trustedProxies) != 1 {
			t.Fatalf("trustedProxies len = %d, want 1 (only the valid CIDR kept)", len(cfg.trustedProxies))
		}
		if !trustedContains(cfg.trustedProxies, "10.1.2.3") {
			t.Error("kept prefix does not contain 10.1.2.3; want the 10.0.0.0/8 entry retained")
		}
		// A Warn line reporting the malformed COUNT was emitted, and it carries none of
		// the rejected entries: a mis-expanded variable could put a credential in one, so
		// the values never reach the log (CWE-532).
		log := buf.String()
		if log == "" {
			t.Fatal("no slog output; want a Warn reporting the malformed entry count")
		}
		if !strings.Contains(log, "invalid_count=2") {
			t.Errorf("warn log %q does not report invalid_count=2", log)
		}
		for _, bad := range []string{"not-an-ip", "999.999.999.999"} {
			if strings.Contains(log, bad) {
				t.Errorf("warn log %q names the rejected entry %q; malformed values must never be logged", log, bad)
			}
		}
	})
}

// TestLoadConfigAllowedHosts covers ALLOWED_HOSTS parsing via the shared
// httpserver.ParseHostList helper and its threading onto cfg.hostPolicy.
// Contracts: unset yields an INACTIVE policy (any Host accepted, the
// backward-compatible default), a valid list canonicalizes into an
// exact-match gate, a malformed entry is warned and DROPPED while the valid
// subset is kept, and an all-invalid list stays ACTIVE and empty — deny-all,
// fail closed. Serial: mutates the process-global default logger and env.
func TestLoadConfigAllowedHosts(t *testing.T) {
	allows := func(t *testing.T, policy *httpserver.HostPolicy, host, remoteAddr string) bool {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "http://"+host+"/probe", nil)
		if remoteAddr != "" {
			req.RemoteAddr = remoteAddr
		}
		return policy.Allows(req)
	}

	t.Run("unset yields an inactive policy (any Host accepted)", func(t *testing.T) {
		setServerEnv(t, nil)
		cfg, err := loadConfig()
		if err != nil {
			t.Fatalf("loadConfig() error: %v", err)
		}
		if cfg.hostPolicy.Active() {
			t.Error("hostPolicy is active for an unset ALLOWED_HOSTS; want the permissive backward-compatible default")
		}
		if !allows(t, cfg.hostPolicy, "anything.example:7681", "") {
			t.Error("inactive policy rejected a request; unset ALLOWED_HOSTS must accept every Host")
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

	t.Run("malformed entries are warned and dropped, valid subset kept", func(t *testing.T) {
		var buf bytes.Buffer
		capture.SwapDefault(t, slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn})))

		setServerEnv(t, map[string]string{"ALLOWED_HOSTS": "http://term.example.com, localhost"})
		cfg, err := loadConfig()
		if err != nil {
			t.Fatalf("loadConfig() error: %v", err)
		}
		if got := cfg.hostPolicy.Size(); got != 1 {
			t.Fatalf("hostPolicy size = %d, want 1 (the malformed entry dropped, the valid one kept)", got)
		}
		if !allows(t, cfg.hostPolicy, "localhost:7681", "192.168.1.50:44444") {
			t.Error("valid entry localhost missing from the allowlist")
		}
		if !strings.Contains(buf.String(), "invalid_count=1") {
			t.Errorf("warn log %q does not report invalid_count=1", buf.String())
		}
		if strings.Contains(buf.String(), "http://term.example.com") {
			t.Errorf("warn log %q names the rejected entry; malformed values must never be logged", buf.String())
		}
	})

	t.Run("all-invalid list fails closed (active empty, deny-all warned)", func(t *testing.T) {
		var buf bytes.Buffer
		capture.SwapDefault(t, slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn})))

		setServerEnv(t, map[string]string{"ALLOWED_HOSTS": ":7681"})
		cfg, err := loadConfig()
		if err != nil {
			t.Fatalf("loadConfig() error: %v", err)
		}
		if !cfg.hostPolicy.Active() || cfg.hostPolicy.Size() != 0 {
			t.Fatalf("hostPolicy active=%v size=%d, want an active empty policy (fail closed, never fall open)", cfg.hostPolicy.Active(), cfg.hostPolicy.Size())
		}
		if allows(t, cfg.hostPolicy, "term.example.com:7681", "192.168.1.50:44444") {
			t.Error("non-loopback request admitted by an active empty policy; all-invalid configuration must deny-all")
		}
		if !allows(t, cfg.hostPolicy, "127.0.0.1:7681", "127.0.0.1:54321") {
			t.Error("loopback healthcheck shape rejected; the carve-out must survive an all-invalid configuration")
		}
		if !strings.Contains(buf.String(), "no usable entries") {
			t.Errorf("warn log %q does not name the deny-all state", buf.String())
		}
	})
}

// hostPolicyFor builds an active HostPolicy from entries with this app's
// options (loopback carve-out + the ALLOWED_HOSTS 403 message), failing the
// test on any invalid entry — handler tests configure only valid lists.
func hostPolicyFor(t *testing.T, entries ...string) *httpserver.HostPolicy {
	t.Helper()
	policy, invalid := httpserver.ParseHostList(entries,
		httpserver.WithLoopbackExempt(true),
		httpserver.WithHostAllowlistError("host_not_allowed",
			"host not allowed. Add it to ALLOWED_HOSTS to serve this hostname"))
	if len(invalid) > 0 {
		t.Fatalf("test allowlist has invalid entries: %v", invalid)
	}
	return policy
}

// TestHostAllowlistGatesRoutes pins the ALLOWED_HOSTS anti-DNS-rebinding
// gate through the real middleware stack: a rebinding attack makes an
// attacker-controlled hostname resolve to this server, so Origin and Host
// AGREE and CrossOriginProtection alone admits the request — the exact-host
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

	t.Run("zero-value config stays permissive", func(t *testing.T) {
		open := newTestHandler(t, config{}, &ready, nil)
		rec := httptest.NewRecorder()
		open.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://anything.example:7681/healthz", nil))
		if rec.Code != http.StatusOK {
			t.Errorf("GET /healthz with no host policy = %d, want %d (unset ALLOWED_HOSTS must stay backward compatible)", rec.Code, http.StatusOK)
		}
	})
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
		password:   "pw",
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
		h.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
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
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/sessions", nil))
		return rec.Code
	}
	// Seen acks from every open page draw no create token: more of them than the
	// burst all reach the REST handler, and the whole create burst is still left.
	for i := range sessionCreateBurst + 1 {
		restHit.Store(false)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/sessions/x/seen", strings.NewReader(`{"seq":1}`)))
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
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/sessions/"+tc.id+"/seen", strings.NewReader(tc.body)))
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
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/sessions", nil))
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
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(req.method, req.path, http.NoBody))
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
	// not merely id-free: a suffix ladder matched "/title" and not "/pinned-title",
	// so every rename used to log as if it were a DELETE of the session.
	if !strings.Contains(log, "path=/api/sessions/{id}/pinned-title") {
		t.Errorf("access log = %q, want a template-path access line for the rename route", log)
	}
	// An unserved subresource is recorded as unmatched, not collapsed onto a
	// route it is not — the marker is the library's, so this app and
	// web-terminal-kiro can no longer disagree about its shape.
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
// malformed key's 400, CrossOriginProtection's 403, basicAuth's 401) must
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
// reach to attach to a live terminal (CWE-532); the app previously logged the
// whole id and nothing failed, found by audit rather than CI. The factory
// binds only terminal.LogID's truncated form; this drives the real session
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
	h := newTestHandler(t, config{username: "admin", password: "pw"}, &ready, nil)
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
		h := newTestHandler(t, config{username: "admin", password: "pw"}, &ready, nil)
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
		cfg := config{username: "admin", password: "pw", hostPolicy: hostPolicyFor(t, "term.example.com")}
		h := newTestHandler(t, cfg, &ready, nil)
		get := func(host, pass string) int {
			req := httptest.NewRequest(http.MethodGet, "http://"+host+"/", nil)
			req.RemoteAddr = "192.168.1.50:44444"
			req.SetBasicAuth("admin", pass)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			return rec.Code
		}
		// The host gate stays OUTSIDE the throttle: a rebinding probe is not a
		// credential attempt, so it must not be able to drain the bucket and
		// throttle the real operator out of their own server.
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
		cfg.username, cfg.password = "admin", "pw"
		h := newTestHandler(t, cfg, &ready, nil)
		return func(q req) *httptest.ResponseRecorder {
			r := httptest.NewRequest(http.MethodGet, cmp.Or(q.path, "/"), nil)
			r.RemoteAddr = q.addr + ":44444"
			r.SetBasicAuth("admin", q.pass)
			if q.cookie != "" {
				r.AddCookie(&http.Cookie{Name: knownBrowserCookie, Value: q.cookie})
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
			username: "admin", password: "pw",
			trustedProxies: []netip.Prefix{netip.MustParsePrefix("192.0.2.1/32")},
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
			username: "admin", password: "pw",
			trustedProxies: []netip.Prefix{netip.MustParsePrefix(proxy + "/32")},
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

// TestFailedAuthThrottleInertWithoutPassword pins the inert mode. With no
// AUTH_PASSWORD this app is deliberately unauthenticated — there is no credential
// to fail — so the throttle must not exist: newHandler builds neither it nor its
// token bucket, and Chain skips the nil entry. Any 429 here would be a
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

// TestCanonicalPathGuard pins the canonical-path guard (httpserver.
// CanonicalRequestPath). ServeMux cleans the request path before selecting
// a pattern and answers 307 when it differs, before any handler runs — a
// SUCCESS status to a client that does not follow redirects, so a probe of
// `//healthz` would pass having never invoked the readiness gate. The guard
// refuses those spellings on the probe and session-API surfaces; the static
// mount keeps its redirects.
func TestCanonicalPathGuard(t *testing.T) {
	var ready health.Status
	ready.Set(true)
	h := newTestHandler(t, config{}, &ready, nil)
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}

	t.Run("guarded prefixes refuse a non-canonical spelling", func(t *testing.T) {
		// Each of these is a path ServeMux would answer 307 for, on a route
		// whose caller is a machine that may not follow it.
		for _, path := range []string{
			"//healthz",
			"/./healthz",
			"/anything/../healthz",
			"//api/sessions",
			"/api/./sessions",
			"//api/sessions/events",
			"/api/sessions/x/../events",
		} {
			rec := get(path)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("GET %q = %d, want 400 (a 307 here reads as success to a probe without -L)", path, rec.Code)
			}
			if body := rec.Body.String(); !strings.Contains(body, "non_canonical_path") {
				t.Errorf("GET %q body = %q, want the non_canonical_path envelope", path, body)
			}
			if loc := rec.Header().Get("Location"); loc != "" {
				t.Errorf("GET %q set Location %q; the guard must refuse, not redirect", path, loc)
			}
		}
	})

	t.Run("canonical spellings on the same routes pass", func(t *testing.T) {
		for path, want := range map[string]int{
			healthzPath:            http.StatusOK,
			"/api/sessions":        http.StatusOK,
			"/api/sessions/events": http.StatusOK,
			"/api/sessions/abc123": http.StatusOK,
			"/healthz/":            http.StatusNotFound, // canonical, simply not a route
		} {
			if code := get(path).Code; code != want {
				t.Errorf("GET %q = %d, want %d (the guard must not touch a canonical path)", path, code, want)
			}
		}
	})

	t.Run("static paths keep their redirects", func(t *testing.T) {
		// The cleaning redirect a browser follows, on the unguarded static
		// mount. Refusing these would break relative asset loads that work
		// today for no gain.
		for _, path := range []string{"//", "//index.html", "//favicon.svg"} {
			rec := get(path)
			if rec.Code != http.StatusTemporaryRedirect {
				t.Errorf("GET %q = %d, want 307 (static redirects are legitimate and must survive the guard)", path, rec.Code)
			}
			if rec.Header().Get("Location") == "" {
				t.Errorf("GET %q = 307 with no Location", path)
			}
		}
		// The file-server redirect on an ALREADY-canonical path, which the
		// guard never had a verdict on: /index.html is served as "./".
		if rec := get("/index.html"); rec.Code != http.StatusMovedPermanently {
			t.Errorf("GET /index.html = %d, want 301 (the file server's own redirect must survive)", rec.Code)
		}
	})

	t.Run("the WebSocket route is deliberately out of scope", func(t *testing.T) {
		// A WebSocket client cannot mistake a 3xx handshake for success, and
		// the engine answers a uniform 426 on /ws to keep it unprobeable — an
		// app-shaped 400 on some spellings would undo that.
		if rec := get("//ws"); rec.Code != http.StatusTemporaryRedirect {
			t.Errorf("GET //ws = %d, want 307 (/ws is not guarded)", rec.Code)
		}
	})

	t.Run("an encoded dot segment is not refused", func(t *testing.T) {
		// The guard is fed r.URL.EscapedPath(), the value ServeMux itself
		// cleans, so its verdict is exactly "would the mux redirect this?".
		// %2e%2e is not a dot segment on the wire, ServeMux draws no redirect
		// for it, and the request reaches the handler as it did before this
		// control existed. Feeding the decoded path instead would refuse it —
		// a wider policy that was available and deliberately not taken.
		if code := get("/api/sessions/%2e%2e").Code; code != http.StatusOK {
			t.Errorf("GET /api/sessions/%%2e%%2e = %d, want 200 (the guard tracks the mux's cleaning, no wider)", code)
		}
	})

	t.Run("auth answers before the guard does", func(t *testing.T) {
		// The guard is innermost, so an unauthenticated caller learns nothing
		// about route spelling.
		var authReady health.Status
		authReady.Set(true)
		ah := newTestHandler(t, config{username: "admin", password: "pw"}, &authReady, nil)
		rec := httptest.NewRecorder()
		ah.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "//healthz", nil))
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("unauthenticated GET //healthz = %d, want 401 (auth outranks the path verdict)", rec.Code)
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

// Startup-stage attribution. main used to render four different ERROR messages
// ("invalid configuration", "static assets unavailable", "listen failed", "http
// server exited") and exit in place, so there was no stable field a log query or
// alert rule could key on, and each os.Exit skipped the deferred teardown and had
// to hand-duplicate it — which is how the serve path came to omit cancelBase.
// These tests pin the replacement: a stable VALUE per startup stage, always
// present, and a run that RETURNS instead of exiting.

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

// The load-bearing property, and the reason main was restructured: a startup
// failure RETURNS from run, attributed, rather than calling os.Exit past the
// pending defers. This test can only pass if that holds — an os.Exit here kills
// the test binary — and the config stage is the one failure a test can drive
// without binding a port or breaking the embedded static tree.
//
// Not parallel: t.Setenv forbids it, and run installs the process-global slog
// handler, which the swap restores so the rest of the package keeps its own.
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

// TestLoadConfigWorkDirNamesTheShapeItRejected pins that the three work-dir failures keep
// three distinct remedies. One message for all three used to tell an operator whose mount
// is present but unreadable to add a mount that is already there.
//
// The unreadable case needs a directory the process cannot stat through, so it is skipped
// as root: root traverses a 0000 parent, which makes the case describe the container
// rather than the rule.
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
		"absent":       {path: absent, want: "does not exist"},
		"regular file": {path: regular, want: "not a directory"},
		"unreadable":   {path: unreadableChildPath(t), want: "not readable", skip: os.Geteuid() == 0},
	} {
		t.Run(name, func(t *testing.T) {
			if tc.skip {
				t.Skip("running as root: a 0000 parent is traversable, so this case cannot fail closed")
			}
			setServerEnv(t, map[string]string{"WORK_DIR": tc.path})
			_, err := loadConfig()
			if err == nil {
				t.Fatalf("loadConfig() with WORK_DIR=%q = nil error, want an error", tc.path)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("loadConfig() with WORK_DIR=%q error = %q, want it to mention %q", tc.path, err, tc.want)
			}
		})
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

// TestWSAttachLogRecordsEveryUpgradeAttempt pins the /ws audit record. The
// access logger skips admitted upgrades (WithSkipUpgrades), and neither the
// engine's WebSocketHandler nor the per-session Handler logs an attach, so
// without this middleware the request that PRESENTS the session capability
// token would have no record at all — a leaked id replayable with nothing
// to show an operator (CWE-778). Also pins that the record TRUNCATES the
// token, since an audit trail must not itself be a credential store. Not
// parallel: swaps the process-global slog handler.
func TestWSAttachLogRecordsEveryUpgradeAttempt(t *testing.T) {
	// A session id, which is what /ws carries. Distinctive enough that a leak of it
	// into the log is unmistakable, and shaped like the engine's ids rather than a key.
	const sessionID = "0123456789abcdef0123456789abcdef"

	for name, tc := range map[string]struct {
		headers map[string]string
		want    bool
	}{
		"upgrade attempt": {
			headers: map[string]string{"Upgrade": "websocket", "Connection": "Upgrade"},
			want:    true,
		},
		// A comma-separated Connection is what a proxy sends; the token match must not
		// require the header to be exactly "upgrade".
		"upgrade attempt behind a proxy": {
			headers: map[string]string{"Upgrade": "websocket", "Connection": "keep-alive, Upgrade"},
			want:    true,
		},
		// A malformed handshake still presented the token, so it still needs a record.
		"upgrade header without connection": {
			headers: map[string]string{"Upgrade": "websocket"},
			want:    false,
		},
		"plain GET on /ws": {headers: nil, want: false},
	} {
		t.Run(name, func(t *testing.T) {
			var buf bytes.Buffer
			capture.SwapDefault(t, slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})))

			var reached atomic.Bool
			mw := wsAttachLog(nil)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				reached.Store(true)
			}))

			req := httptest.NewRequest(http.MethodGet, terminal.WSPath+"?session="+sessionID, nil)
			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}
			mw.ServeHTTP(httptest.NewRecorder(), req)

			if !reached.Load() {
				t.Error("wsAttachLog did not call the next handler; it must observe, never gate")
			}
			logged := strings.Contains(buf.String(), wsAttachMsg)
			if logged != tc.want {
				t.Errorf("wsAttachLog logged %q = %v, want %v (log: %s)", wsAttachMsg, logged, tc.want, buf.String())
			}
			if strings.Contains(buf.String(), sessionID) {
				t.Errorf("wsAttachLog logged the full session token; it must bind the id through terminal.LogID (log: %s)", buf.String())
			}
		})
	}
}

// TestWSAttachLogIsWiredIntoTheChain pins the middleware's PLACE in
// newHandler, which the unit test above cannot: it calls wsAttachLog
// directly, so dropping the entry from httpserver.Chain would leave that test
// green and the audit record gone. It also pins the placement relative to
// the host gate: a request with a Host the allowlist rejects must still
// leave a record, since a rebinding probe against an unauthenticated PTY is
// exactly the event an operator needs afterwards. Not parallel: swaps the
// process-global slog handler.
func TestWSAttachLogIsWiredIntoTheChain(t *testing.T) {
	var buf bytes.Buffer
	capture.SwapDefault(t, slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})))

	var ready health.Status
	ready.Set(true)
	cfg := config{hostPolicy: hostPolicyFor(t, "term.example.com")}
	h := newTestHandler(t, cfg, &ready, nil)

	req := httptest.NewRequest(http.MethodGet, terminal.WSPath+"?session=deadbeefdeadbeef", nil)
	req.Host = "attacker.example.net"
	req.Header.Set("Upgrade", "websocket")
	req.Header.Set("Connection", "Upgrade")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("GET %s with a disallowed Host = %d, want 403", terminal.WSPath, rec.Code)
	}
	if !strings.Contains(buf.String(), wsAttachMsg) {
		t.Errorf("a refused /ws attach left no %q record; wsAttachLog must sit OUTSIDE the host gate (log: %s)", wsAttachMsg, buf.String())
	}
}

// TestPathUnderAnyMatchesWholeSegments pins the guard's SCOPE at the unit the chain
// cannot show cheaply. pathUnderAny makes two claims nothing else checks: it matches on
// whole segments, and it accepts a prefix written with or without a trailing slash.
//
// A regression to a bare strings.HasPrefix keeps every row of TestCanonicalPathGuard
// green — those rows only ever send in-scope spellings — while //api/sessionsfoo starts
// being answered 400 instead of falling through to the static catch-all.
func TestPathUnderAnyMatchesWholeSegments(t *testing.T) {
	t.Parallel()
	prefixes := []string{healthzPath, terminal.SessionsPath}
	for name, tc := range map[string]struct {
		clean string
		want  bool
	}{
		"the probe itself":       {clean: healthzPath, want: true},
		"the exact create/list":  {clean: terminal.SessionsPath, want: true},
		"the subtree root":       {clean: terminal.SessionsPath + "/", want: true},
		"a session id":           {clean: terminal.SessionsPath + "/abc123", want: true},
		"the SSE stream":         {clean: terminal.SessionsPath + "/events", want: true},
		"a deeper session route": {clean: terminal.SessionsPath + "/abc123/pinned-title", want: true},
		// The two shapes a careless prefix test gets wrong: a longer sibling NAME.
		"a longer sibling of the probe":    {clean: healthzPath + "extra", want: false},
		"a longer sibling of the sessions": {clean: terminal.SessionsPath + "foo", want: false},
		"the parent of the sessions":       {clean: "/api", want: false},
		"the static root":                  {clean: "/", want: false},
		"a static asset":                   {clean: "/index.html", want: false},
		"the terminal socket":              {clean: terminal.WSPath, want: false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := pathUnderAny(tc.clean, prefixes); got != tc.want {
				t.Errorf("pathUnderAny(%q, %v) = %v, want %v", tc.clean, prefixes, got, tc.want)
			}
		})
	}

	// The engine names the same scope two ways, so the verdicts must agree: a prefix
	// spelled with a trailing slash must not silently narrow the guard.
	for _, clean := range []string{terminal.SessionsPath, terminal.SessionsPath + "/x", "/api", "/"} {
		bare := pathUnderAny(clean, []string{terminal.SessionsPath})
		slashed := pathUnderAny(clean, []string{terminal.SessionsSubtreePath})
		if bare != slashed {
			t.Errorf("pathUnderAny(%q) = %v for SessionsPath but %v for SessionsSubtreePath; the two constants must name one scope", clean, bare, slashed)
		}
	}
}

// TestCanonicalPathGuardRefusalEnvelope pins what the refusal BODY carries, which the
// status-code rows do not reach.
//
// Two properties. A refused control-plane call must correlate with its access-log line,
// so the envelope carries a request id. And the refusal must not echo the caller's own
// request target back: net/http accepts up to MaxHeaderBytes (1 MiB by default) of
// request line, so reflecting the path would turn a one-line refusal into a
// caller-sized response body, and the sender already has the value.
func TestCanonicalPathGuardRefusalEnvelope(t *testing.T) {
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
	if envelope.Error != canonicalPathRefusal {
		t.Errorf("refusal message = %q, want the canonicalPathRefusal const %q", envelope.Error, canonicalPathRefusal)
	}
	if envelope.RequestID == "" {
		t.Error("refusal carries no request_id; a refused call must correlate with its access-log line")
	}
	if strings.Contains(rec.Body.String(), marker) {
		t.Errorf("refusal body echoes the caller's request target: %s", rec.Body.String())
	}
}

// TestCanonicalPathGuardRefusesTheSideEffect pins the guard on the route that motivates
// it. Every other guard row is a GET; POST /api/sessions forks a PTY, and the guard exists
// because a 307 there is read as success by a client without -L — a caller that believes
// it created a session when nothing ran.
//
// The zero-hit assertion means "refused" only because the canonical spelling is asserted
// to reach the stub in the same test; otherwise it would also pass on an unreachable route.
func TestCanonicalPathGuardRefusesTheSideEffect(t *testing.T) {
	var ready health.Status
	ready.Set(true)
	var restHit atomic.Bool
	h, err := newHandler(&config{}, terminal.SessionHandlers{WS: stubHandler{}, REST: stubHandler{hit: &restHit}, Events: stubHandler{}}, &ready)
	if err != nil {
		t.Fatalf("newHandler() error: %v", err)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "//api/sessions", nil))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("POST //api/sessions = %d, want 400", rec.Code)
	}
	if restHit.Load() {
		t.Error("POST //api/sessions reached the session REST handler; the guard must refuse before the side effect")
	}
	if loc := rec.Header().Get("Location"); loc != "" {
		t.Errorf("POST //api/sessions carries Location %q; a redirect is a success status to a client without -L", loc)
	}

	// The canonical spelling still creates: the zero above is a refusal, not an
	// unreachable route.
	restHit.Store(false)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, terminal.SessionsPath, nil))
	if !restHit.Load() {
		t.Errorf("POST %s did not reach the session REST handler (status %d); the guard must pass a canonical request through", terminal.SessionsPath, rec.Code)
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

// TestIsWebSocketUpgradeRequiresBothListTokens pins the attach-record predicate at the
// unit. Both header tokens are required, each may arrive as a repeated field line or a
// comma list, matching is case- and whitespace-insensitive, and a token SUBSTRING must not
// match. A divergence here is silent: it drops the audit record for a request that
// presented a session capability token, which is the one thing wsAttachLog exists for.
func TestIsWebSocketUpgradeRequiresBothListTokens(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		headers map[string][]string
		want    bool
	}{
		"both, plain": {
			headers: map[string][]string{"Upgrade": {"websocket"}, "Connection": {"Upgrade"}},
			want:    true,
		},
		"comma list from a proxy": {
			headers: map[string][]string{"Upgrade": {"websocket"}, "Connection": {"keep-alive, Upgrade"}},
			want:    true,
		},
		"repeated field lines": {
			headers: map[string][]string{"Upgrade": {"websocket"}, "Connection": {"keep-alive", "Upgrade"}},
			want:    true,
		},
		"padded and mixed case": {
			headers: map[string][]string{"Upgrade": {"  WebSocket  "}, "Connection": {" UPGRADE "}},
			want:    true,
		},
		"upgrade only":    {headers: map[string][]string{"Upgrade": {"websocket"}}, want: false},
		"connection only": {headers: map[string][]string{"Connection": {"Upgrade"}}, want: false},
		"neither":         {headers: nil, want: false},
		// A substring must not match, or an unrelated protocol negotiation would be
		// recorded as a terminal attach.
		"upgrade token is a superstring":    {headers: map[string][]string{"Upgrade": {"websocket-v2"}, "Connection": {"Upgrade"}}, want: false},
		"connection token is a superstring": {headers: map[string][]string{"Upgrade": {"websocket"}, "Connection": {"upgrader"}}, want: false},
		"a different protocol":              {headers: map[string][]string{"Upgrade": {"h2c"}, "Connection": {"Upgrade"}}, want: false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(http.MethodGet, terminal.WSPath, nil)
			for k, vals := range tc.headers {
				for _, v := range vals {
					req.Header.Add(k, v)
				}
			}
			if got := isWebSocketUpgrade(req); got != tc.want {
				t.Errorf("isWebSocketUpgrade(%v) = %v, want %v", tc.headers, got, tc.want)
			}
		})
	}
}

// TestCrossOriginProtectionGatesUnsafeMethods pins the CSRF layer: no test
// in this package sent an Origin header before, so the whole entry could be
// deleted from httpserver.Chain with the suite green.
// http.CrossOriginProtection returns early for GET, HEAD and OPTIONS as
// safe methods, so the layer governs the state-changing session REST calls
// and never the /ws handshake, which is a GET. The same-origin case is
// asserted alongside the cross-origin one, since a handler that refused
// everything would satisfy the negative test alone.
func TestCrossOriginProtectionGatesUnsafeMethods(t *testing.T) {
	var ready health.Status
	ready.Set(true)
	var restHit atomic.Bool
	h, err := newHandler(&config{}, terminal.SessionHandlers{WS: stubHandler{}, REST: stubHandler{hit: &restHit}, Events: stubHandler{}}, &ready)
	if err != nil {
		t.Fatalf("newHandler() error: %v", err)
	}

	post := func(origin string) (int, bool) {
		restHit.Store(false)
		req := httptest.NewRequest(http.MethodPost, terminal.SessionsPath, nil)
		req.Host = "term.example.com"
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code, restHit.Load()
	}

	code, reached := post("https://attacker.example.net")
	if code != http.StatusForbidden {
		t.Errorf("cross-origin POST %s = %d, want 403", terminal.SessionsPath, code)
	}
	if reached {
		t.Error("cross-origin POST reached the session REST handler; CrossOriginProtection must refuse it")
	}

	// Same-origin must pass, or the assertion above is satisfied by a layer that refuses
	// everything.
	restHit.Store(false)
	req := httptest.NewRequest(http.MethodPost, terminal.SessionsPath, nil)
	req.Host = "term.example.com"
	req.Header.Set("Origin", "http://term.example.com")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if !restHit.Load() {
		t.Errorf("same-origin POST %s did not reach the REST handler (status %d); the CSRF layer must admit it", terminal.SessionsPath, rec.Code)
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
		h.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		cc := rec.Header().Get("Cache-Control")
		if !strings.Contains(cc, "no-store") {
			t.Errorf("%s %s (status %d) Cache-Control = %q, want it to carry no-store: the session id is an attach capability", tc.method, tc.path, rec.Code, cc)
		}
	}
}

// TestWarnIfPID1StaysSilentUnderAnInit pins the half of the PID-1 guard a test can reach:
// with an init present this process is not PID 1, so nothing is warned. It is what
// regresses if the condition is ever inverted.
//
// Not parallel: it replaces the process-global logger.
func TestWarnIfPID1StaysSilentUnderAnInit(t *testing.T) {
	if os.Getpid() == 1 {
		t.Skip("the test binary IS pid 1 here, so the silent case is unreachable")
	}
	var buf bytes.Buffer
	capture.SwapDefault(t, slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn})))

	warnIfPID1()

	if buf.Len() != 0 {
		t.Errorf("warnIfPID1() warned while not running as PID 1: %s", buf.String())
	}
}
