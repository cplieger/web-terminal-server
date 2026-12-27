// Command web-terminal-server is a thin, generic web terminal: it runs a
// configured command in a PTY and serves the @cplieger/web-terminal-ui front
// end over HTTP + WebSocket, using github.com/cplieger/web-terminal-engine/v6.
//
// SECURITY: this is a remote shell. Anyone who can reach the listen address
// and pass auth (if any) gets an interactive process running SESSION_CMD with this
// server's privileges. It binds loopback (127.0.0.1) by default; only expose
// it on a public interface behind an authenticating reverse proxy, or set
// AUTH_PASSWORD. See README.md.
package main

import (
	"cmp"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"log/slog"
	"math"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"path"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/cplieger/go/envx/v3"
	"github.com/cplieger/go/health/v2"
	"github.com/cplieger/go/httpserver/v3"
	"github.com/cplieger/go/httpwire"
	"github.com/cplieger/go/masked"
	"github.com/cplieger/go/slogx"
	"github.com/cplieger/web-terminal-engine/v6/terminal"
)

// staticFS holds the bundled front end; the dev-build script and the Dockerfile
// generate its compiled assets before `go build`.
//
//go:embed static
var staticFS embed.FS

const (
	defaultAddr     = "127.0.0.1:7681"
	defaultCmd      = "/bin/bash"
	defaultUsername = "admin"
)

// healthzPath is the readiness route: the image's baked HEALTHCHECK target,
// the path WithProbeLogLevel quiets and the one path the login exempts.
const healthzPath = "/healthz"

// reasonNotServing is the /healthz reason while the listener is not serving:
// before startup completes and from the start of a drain.
const reasonNotServing = "starting up or shutting down"

// applyIntEnv parses an integer env var into *dst, leaving it unchanged when
// unset/empty, and rejects a non-integer or a value below min.
//
// A rejection names the key and accepted shape only, never the value, even a
// parsed one: a compose interpolation mistake can put a credential on any
// variable, and this error reaches main's one startup log line (CWE-532).
func applyIntEnv(key envx.Key, minVal int, dst *int) error {
	n, ok, err := envx.IntStrict(key)
	if err != nil || (ok && n < minVal) {
		return fmt.Errorf("%s must be an integer >= %d", key, minVal)
	}
	if ok {
		*dst = n
	}
	return nil
}

// applyDurationEnv parses a Go duration env var into *dst, same name-only
// rejection as applyIntEnv.
func applyDurationEnv(key envx.Key, dst *time.Duration) error {
	d, ok, err := envx.DurationStrict(key)
	if err != nil || (ok && d < 0) {
		return fmt.Errorf("%s must be a non-negative Go duration", key)
	}
	if ok {
		*dst = d
	}
	return nil
}

// applyBoolEnv parses a boolean env var into *dst. Strict, not "any non-empty
// is true": this flag decides whether output is written to browser storage,
// so a typo like PERSIST_SCROLLBACK=flase should fail startup, not persist
// silently.
func applyBoolEnv(key envx.Key, dst *bool) error {
	v, ok, err := envx.BoolStrict(key)
	if err != nil {
		return err
	}
	if ok {
		*dst = v
	}
	return nil
}

// proxies answers the proxies trusted now, and nil trusts none. Read it anew for
// each request: a trusted network leaves the host's own addresses out, and those
// can change.
type proxies func() []netip.Prefix

func (p proxies) live() []netip.Prefix {
	if p == nil {
		return nil
	}
	return p()
}

// watchTrustedProxies reads TRUSTED_PROXIES, a comma-separated list of proxy
// addresses and networks, and keeps the set current until ctx ends. Unset yields
// nil: X-Forwarded-For is ignored and the socket peer is the client. A refused
// entry counts for nothing and leaves the others alone; the warning gives
// positions only, since a compose mistake could put a credential here.
func watchTrustedProxies(ctx context.Context) proxies {
	const key = "TRUSTED_PROXIES"
	entries := strings.Split(os.Getenv(key), ",")
	if !slices.ContainsFunc(entries, func(e string) bool { return strings.TrimSpace(e) != "" }) {
		return nil
	}
	set, refused := httpserver.NewTrustedProxies(ctx, entries, slog.Default())
	if len(refused) > 0 {
		slog.Warn(key+" has refused entries; they count for nothing, the others are judged on their own",
			"positions", entryPositions(refused),
			"hint", "write a proxy as its address, such as 192.0.2.10, or as its network, such as 172.18.0.0/16; a network that names everybody, such as 0.0.0.0/0, is refused")
	}
	return set.Live
}

// entryPositions turns a parser's zero-based refused indexes into the
// one-based positions an operator counts in a comma-separated setting.
func entryPositions(indexes []int) []int {
	positions := make([]int, len(indexes))
	for i, idx := range indexes {
		positions[i] = idx + 1
	}
	return positions
}

// allowedHosts reads ALLOWED_HOSTS into the policy the host check and
// crossOrigin share. Rebinding makes Origin and Host agree, so only a Host
// allowlist closes it (CWE-346). The policy is always active: unset, blank or
// all-refused admits only a request over loopback
// (WithLoopbackExempt), such as the healthcheck. A refused entry is warned by
// position only, since a compose mistake could put a credential here.
func allowedHosts() *httpserver.HostPolicy {
	const key = "ALLOWED_HOSTS"
	policy, refused := httpserver.ParseHostSetting(key, httpserver.SplitHostSetting(os.Getenv(key)),
		httpserver.WithLoopbackExempt(true),
		httpserver.WithHostResponder(errorResponder))
	switch {
	case len(refused.Setting) > 0:
		slog.Warn(key+" has entries no browser-sent Host can match; dropped them, the host check stays active",
			"positions", entryPositions(refused.Setting), "kept", policy.Size(),
			"hint", "use bare host names or IPs only (no scheme, path or CIDR), e.g. localhost,192.0.2.10,term.example.com; a lone port like :7681 belongs in LISTEN_ADDR; with none kept, only a request over loopback is answered")
	case policy.Size() == 0:
		slog.Warn(key+" is unset or blank; every host is refused until it is listed, except over loopback",
			"hint", "set "+key+" to every host name or IP you browse to, e.g. localhost,192.0.2.10,term.example.com; a browser reaching a container through a published port is not on its loopback, so list localhost too")
	}
	return policy
}

// config holds the resolved server settings parsed from the environment.
type config struct {
	hostPolicy *httpserver.HostPolicy
	// scrollback is the operator's depth, or nil when unset — the handler is
	// then built without WithScrollbackCapacity and inherits the engine's
	// default (shared across sibling apps). A pointer so "unset" is the zero
	// value: 0 is a legal depth meaning "retain nothing".
	scrollback     *int
	addr           string
	workDir        string
	username       string
	password       masked.Secret
	command        []string
	trustedProxies proxies // set by run, since it watches the host
	idleReaper     time.Duration
	maxSessions    int // 0 is no limit
	// persistScrollback lets the browser keep recent scrollback in
	// localStorage so a reloaded/discarded tab resumes with a delta. ON by
	// default; static_persist.go carries the rest.
	persistScrollback bool
}

// loadConfig parses and validates the environment. Returns an error rather
// than exiting: run owns every failure path, main owns the single exit.
func loadConfig() (config, error) {
	c := config{
		addr:        listenAddr(),
		command:     strings.Fields(cmp.Or(envx.String(envx.K("SESSION_CMD")), defaultCmd)),
		workDir:     os.Getenv("WORK_DIR"),
		username:    cmp.Or(envx.String(envx.K("AUTH_USERNAME")), defaultUsername),
		hostPolicy:  allowedHosts(),
		maxSessions: terminal.DefaultMaxSessions,
		// PERSIST_SCROLLBACK is the opt-OUT; see static_persist.go.
		persistScrollback: true,
	}
	if len(c.command) == 0 {
		return config{}, errors.New("SESSION_CMD is empty")
	}
	password, err := takePassword()
	if err != nil {
		return config{}, err
	}
	c.password = password
	// Local sentinel, not a config field: exists only to detect "the operator
	// said nothing" via applyIntEnv, which writes only when set. Keeping it
	// out of the struct is what leaves config{}'s zero value meaning "engine
	// default" instead of "scrollback disabled".
	scrollbackUnset := -1
	scrollbackLines := scrollbackUnset
	// Both validators run before returning so two simultaneously malformed
	// values surface in one startup failure instead of one restart apart.
	if err := errors.Join(
		applyIntEnv(envx.K(terminal.ScrollbackEnvVar), 0, &scrollbackLines),
		applyDurationEnv(envx.K("IDLE_TIMEOUT"), &c.idleReaper),
		applyIntEnv(envx.K(terminal.MaxSessionsEnvVar), 0, &c.maxSessions),
		applyBoolEnv(envx.K("PERSIST_SCROLLBACK"), &c.persistScrollback),
	); err != nil {
		return config{}, err
	}
	if scrollbackLines != scrollbackUnset {
		// The shallow-but-nonzero middle is honoured by the ring yet too
		// shallow for demand-paged history; the engine owns this clamp so all
		// three consumers apply it identically.
		// The engine's reason quotes the operator's number, so the warning is
		// this app's own fixed text; negatives were refused above.
		capacity, reason := terminal.ClampScrollbackCapacity(scrollbackLines)
		if reason != "" {
			text := " is below the depth demand-paged history needs; using the minimum"
			if capacity < scrollbackLines {
				text = " is above the largest depth; using that"
			}
			slog.Warn(terminal.ScrollbackEnvVar+text, "lines", capacity)
		}
		c.scrollback = &capacity
	}
	if c.workDir != "" {
		if err := checkWorkDir(c.workDir); err != nil {
			return config{}, err
		}
	}
	return c, nil
}

// takePassword reads the login password and removes both of its variables from
// the environment, which every session inherits: `env` in a shell, or a crash
// report of a program run there, must not show it. Call it once: a second call
// finds no password and reports none.
func takePassword() (masked.Secret, error) {
	password, _, err := envx.OptionalSecret(envx.K("AUTH_PASSWORD"))
	for _, key := range []string{"AUTH_PASSWORD", "AUTH_PASSWORD_FILE"} {
		_ = os.Unsetenv(key) // fails only on an invalid name
	}
	return password, err
}

// checkWorkDir refuses a WORK_DIR that is not a directory this process can
// enter. Its error names the key and the shape but never the path,
// which a miswired variable could fill with a credential (CWE-532).
func checkWorkDir(dir string) error {
	fi, err := os.Stat(dir)
	switch {
	// Three shapes, three remedies: one message for all three would tell an
	// operator whose mount cannot be entered to add a mount already there.
	case errors.Is(err, fs.ErrNotExist):
		return errors.New("WORK_DIR does not exist")
	case err != nil:
		return workDirNotEnterable(errors.Unwrap(err))
	// The engine sets cmd.Dir here, so a regular file passes startup and fails
	// only when the PTY child can't spawn on first connect.
	case !fi.IsDir():
		return errors.New("WORK_DIR is not a directory")
	}
	if errno := workDirSearch(dir); errno != nil {
		return workDirNotEnterable(errno)
	}
	return nil
}

// workDirSearch is a seam so a test can deny search as root, which no mode bit does.
var workDirSearch = searchErrno

// workDirNotEnterable takes the errno alone: the *fs.PathError around it quotes
// the path.
func workDirNotEnterable(errno error) error {
	return fmt.Errorf("WORK_DIR cannot be entered: %w", errno)
}

// main is the process's ONLY exit site. Everything else lives in run, which
// reports failure by returning an error, so no branch can exit past a pending
// defer.
func main() {
	if len(os.Args) == 2 && os.Args[1] == "health" {
		// net/http logs peer bytes through the default logger, and Docker
		// collects this stderr (probe's package doc).
		log.SetOutput(io.Discard)
		os.Exit(healthCommand(os.Stderr, listenAddr()))
	}
	if err := run(); err != nil {
		reportStartupFailure(os.Stderr, err)
		os.Exit(1)
	}
}

// logFormat is the encoding of both the app's handler and the failure record.
const logFormat = slogx.Text

// reportStartupFailure writes the one record of a failed start through a
// private handler fixed at ERROR: LOG_LEVEL accepts levels above error, which
// would filter the record out, and lowering the shared level instead would let
// an in-flight request's own ERROR past the operator's filter. stage is what a
// log query keys on, so it stays a stable value.
func reportStartupFailure(w io.Writer, err error) {
	h, _ := slogx.NewHandler(slogx.Options{Output: w, Format: logFormat, Level: slog.LevelError})
	slog.New(h).Error("web-terminal-server exited with error", "stage", stageOf(err), "error", err)
}

// shutdownGrace bounds the whole graceful stop. The engine's own teardown
// budget can exceed this (cmd.WaitDelay alone reaps a stubborn child for 5s),
// so this server would rather log the overrun than hold the container past
// its stop timeout.
const shutdownGrace = 5 * time.Second

// The startup stages a failure can be attributed to. Values, not messages —
// an operator's log query or alert rule matches these, so renaming one is a
// breaking change to the log surface.
const (
	stageConfig = "config" // the environment is invalid
	stageStatic = "static" // the embedded static tree or its CSP is unusable
	stageListen = "listen" // the listener could not bind
	stageServe  = "serve"  // the HTTP server exited with an error
	// stageUnknown is emitted for a failure nobody attributed, so a query can
	// distinguish "no stage" from "no match".
	stageUnknown = "unknown"
)

// stageError attributes a startup failure to a stage without changing what
// the error says.
type stageError struct {
	err   error
	stage string
}

func (e *stageError) Error() string { return e.err.Error() }

func (e *stageError) Unwrap() error { return e.err }

// atStage attributes err to a stage.
func atStage(stage string, err error) error {
	return &stageError{stage: stage, err: err}
}

// stageOf reports the stage a failure was attributed to, or stageUnknown.
func stageOf(err error) string {
	if se, ok := errors.AsType[*stageError](err); ok {
		return se.stage
	}
	return stageUnknown
}

// setupLogging installs the slog handler. LOG_LEVEL is parsed here, not in
// loadConfig, so the level is known BEFORE the handler installs and every
// later record emits at the configured level. A bad value is
// diagnosable-not-fatal: warn and run at info.
func setupLogging() {
	logLevel, logLevelOK := slogx.ParseLevel(envx.String(envx.K("LOG_LEVEL")), slog.LevelInfo)
	slogx.Setup(slogx.Options{Format: logFormat, Level: logLevel})
	if !logLevelOK {
		// Field-name-only: a compose expansion mistake could put a secret in
		// the value.
		slog.Warn("unparseable LOG_LEVEL; using the info default",
			"hint", "use debug, info, warn, or error")
	}
}

// run is the composition root: wires the session manager, route table and
// HTTP server, then blocks on the signal-driven lifecycle. Keeping the body
// here rather than in main lets the deferred teardown run on every failure path.
func run() error {
	setupLogging()

	cfg, err := loadConfig()
	if err != nil {
		return atStage(stageConfig, fmt.Errorf("invalid configuration: %w", err))
	}

	warnIfExposed(cfg.addr, cfg.password)
	warnIfPID1()

	baseCtx, cancelBase := context.WithCancel(context.Background())
	defer cancelBase()
	cfg.trustedProxies = watchTrustedProxies(baseCtx)

	// Each session gets its own PTY-backed handler.
	mgrOpts := []terminal.ManagerOption{
		terminal.WithManagerLogger(slog.Default()),
		terminal.WithErrors(terminal.ErrorResponder(errorResponder)),
		terminal.WithMaxSessions(cfg.maxSessions),
	}
	if cfg.idleReaper > 0 {
		mgrOpts = append(mgrOpts, terminal.WithIdleReaper(cfg.idleReaper))
	}
	mgr := terminal.NewSessionManager(sessionFactory(&cfg), mgrOpts...)

	// Blocking teardown on whatever budget the caller hands it. An expiry
	// means a session's teardown didn't finish inside the grace — otherwise
	// silent, since the process is stopping either way.
	shutdownSessions := func(ctx context.Context) {
		if teardownErr := mgr.Shutdown(ctx); teardownErr != nil {
			slog.Warn("session teardown did not finish within the shutdown grace",
				"grace", shutdownGrace, "error", teardownErr)
		}
	}

	ready := health.NewStatus()

	handler, err := newHandler(&cfg, terminal.SessionHandlers{
		WS:     mgr.WebSocketHandler(),
		REST:   mgr.RESTHandler(),
		Events: mgr.EventsHandler(),
	}, ready)
	if err != nil {
		// The remedy rides inside the error since main renders exactly one
		// line. This stage is a BUILD defect, not a runtime setting.
		return atStage(stageStatic, fmt.Errorf("static assets unavailable: %w"+
			" (a build defect, not a setting: the embedded static/index.html must carry exactly one inline <script> (the importmap),"+
			" exactly one inline <style>, and exactly one wt-persist-scrollback meta marker."+
			" Rebuild the image, or run scripts/dev-build.sh for a local tree."+
			" The container will crash-loop under its restart policy until it is rebuilt)", err))
	}

	// httpserver.NewServer supplies streaming-safe defaults (ReadHeaderTimeout
	// 10s, IdleTimeout 120s, no Read/WriteTimeout — either would cap the
	// hijacked /ws stream's lifetime). WithSlogErrorLog routes net/http's own
	// connection-level lines into slog at Error, since an accept loop that
	// can't accept is an outage for a process that exists only to serve this.
	srv := httpserver.New(handler,
		httpserver.WithSlogErrorLog(slog.LevelError),
	)

	// BaseContext lets run cancel every in-flight request on shutdown: the
	// always-open SSE handler returns only on r.Context().Done(), and
	// srv.Shutdown never interrupts an active stream.
	srv.BaseContext = func(net.Listener) context.Context { return baseCtx }

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ln, err := listen(ctx, cfg.addr)
	if err != nil {
		return atStage(stageListen, err)
	}

	// The effective retained-history depth, resolved for the log: when this
	// app omits the option that number lives in the engine.
	scrollbackLines := terminal.DefaultScrollbackCapacity
	if cfg.scrollback != nil {
		scrollbackLines = *cfg.scrollback
	}
	slog.Info("web-terminal-server listening",
		"addr", cfg.addr, "cmd", strings.Join(cfg.command, " "),
		"work_dir", cfg.workDir, "scrollback", scrollbackLines,
		"auth", !cfg.password.IsZero(), "idle_reaper", cfg.idleReaper, "max_sessions", cfg.maxSessions)
	ready.Set(true)

	// httpserver.Run serves on the pre-bound listener and, on ctx cancellation,
	// runs the pre-drain hook, drains within the grace window, then runs
	// teardown. The pre-drain hook drains the health verdict and cancels
	// in-flight contexts before the drain starts, so /healthz reports 503
	// during the window and open SSE streams unblock (see BaseContext above).
	if err := httpserver.Run(ctx, srv, ln,
		httpserver.WithTeardown(shutdownSessions),
		httpserver.WithShutdownGrace(shutdownGrace),
		httpserver.WithPreDrain(func(context.Context) {
			ready.BeginDrain()
			cancelBase()
			slog.Info("shutting down", "cause", context.Cause(ctx))
		})); err != nil {
		teardownAfterServeError(ctx, shutdownSessions)
		return atStage(stageServe, fmt.Errorf("http server exited: %w", err))
	}
	slog.Info("web-terminal-server stopped")
	return nil
}

// teardownAfterServeError runs teardown on its own grace budget when
// httpserver.Run failed before any signal: Run skips its teardown on a fatal
// serve error, but after a signal it has already run it, and a second pass
// would add a grace window to the stop.
func teardownAfterServeError(signalCtx context.Context, teardown func(context.Context)) {
	if signalCtx.Err() != nil {
		return
	}
	tctx, cancel := context.WithTimeout(context.Background(), shutdownGrace)
	defer cancel()
	teardown(tctx)
}

// listen binds LISTEN_ADDR. A variable so a test can hand main a listener
// whose errors quote an address; TestServeFailureRecordsNeverCarryTheAddress
// pins that none reaches a log (CWE-532).
var listen = func(ctx context.Context, addr string) (net.Listener, error) {
	return httpserver.Listen(ctx, httpserver.ListenSetting{Name: "LISTEN_ADDR", Addr: addr})
}

// sessionCreateGate throttles session creation in aggregate, because each
// admitted POST forks a PTY: a burst of six absorbs a user opening several tabs
// at once, and one token a second bounds sustained churn. Other methods on the
// sessions path pass through without spending a token.
func sessionCreateGate() httpserver.Middleware {
	return httpserver.RateLimiter(6, time.Second,
		httpserver.WithRateLimitWhen(func(r *http.Request) bool {
			return r.Method == http.MethodPost && r.URL.Path == terminal.SessionsPath
		}),
		httpserver.WithRateLimitError(httpwire.CodeRateLimited, "session creation rate exceeded"),
		httpserver.WithRateLimitResponder(errorResponder),
	)
}

// newHandler assembles the HTTP handler: the route mux wrapped in the
// middleware chain (logging, panic recovery, security headers, host
// allowlist, canonical paths, basic auth with its limit, cross-origin
// protection, routes). Session handlers are passed in so a test can
// exercise routing with stubs and no real PTY. ready gates /healthz.
func newHandler(cfg *config, h terminal.SessionHandlers, ready health.Signal) (http.Handler, error) {
	mux := http.NewServeMux()
	// The engine owns its route topology (MountSessionRoutes wires exactly
	// its documented set), so no engine-internal route reaches this surface
	// unannounced. The create gate bounds unbounded PTY forking.
	terminal.MountSessionRoutes(mux, h,
		terminal.WithCreateGate(sessionCreateGate()))
	mux.Handle("GET "+healthzPath, health.CheckHandler(health.Check{Signal: ready, Reason: reasonNotServing}))
	// ServeMux answers 405 itself only when no pattern matches, and the "/"
	// static mount matches every method.
	mux.HandleFunc(healthzPath, func(w http.ResponseWriter, r *http.Request) {
		httpserver.MethodNotAllowed(w, r, http.MethodGet, http.MethodHead)
	})

	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		return nil, err
	}
	// Apply PERSIST_SCROLLBACK before the static handler sees the tree, so its
	// ETag and gzip body are computed over the bytes the browser receives.
	sub, err = applyPersistFlag(sub, cfg.persistScrollback)
	if err != nil {
		return nil, fmt.Errorf("apply PERSIST_SCROLLBACK: %w", err)
	}
	staticSrv, err := httpserver.StaticHandler(sub, httpserver.WithStaticCacheControl(staticCacheControl))
	if err != nil {
		return nil, err
	}
	mux.Handle("/", staticSrv)

	// Built once from the served index.html so the importmap and style hash
	// tokens always match. Fails loud rather than silently dropping the hardening.
	cspPolicy, err := buildCSPPolicy(sub)
	if err != nil {
		return nil, fmt.Errorf("build CSP: %w", err)
	}

	// Built only when a password is configured; nil skips the Chain entry
	// rather than a predicate that always returns false.
	var authMW httpserver.Middleware
	if !cfg.password.IsZero() {
		gate, gateErr := newBasicAuthGate(cfg.username, cfg.password.Reveal(), cfg.trustedProxies)
		if gateErr != nil {
			return nil, fmt.Errorf("build the login check: %w", gateErr)
		}
		authMW = exceptHealthz(gate.middleware)
	}

	clientIP := func(r *http.Request) string {
		return httpserver.ClientIP(r, cfg.trustedProxies.live()...)
	}

	// Outermost first, nil entries skipped. Recoverer sits inside Logging so
	// a recovered request logs its 500 rather than the default 200.
	handler := httpserver.Chain(mux,
		httpserver.Logging(httpserver.WithLogger(slog.Default()), httpserver.WithProbeLogLevel(healthzPath), httpserver.WithClientIPFunc(clientIP),
			// Session-id path segments are the /ws attach capability token;
			// rewriting the logged path to the matched route template keeps
			// a live token out of the access log.
			httpserver.WithTemplatePathsUnder(terminal.SessionsSubtreePath),
			// A COMPLETED /ws upgrade gets no access line (the handshake
			// ends the exchange rather than completing it), but every
			// handshake REFUSAL keeps its record — deliberately not
			// WithSkipPaths, which would drop those too.
			httpserver.WithSkipUpgrades(true),
		),
		httpserver.Recoverer(httpserver.WithRecoverLogger(slog.Default()), httpserver.WithRecoverResponder(errorResponder)),
		// The default JSON-only type list keeps the SSE stream (text/event-stream)
		// unbuffered and identity; a /ws 101 is never a compression candidate and
		// its hijack passes through; StaticHandler's assets arrive already gzipped.
		httpserver.Gzip(),
		// Records every /ws upgrade attempt: the access logger skips an
		// admitted stream, so presenting the session capability token would
		// otherwise leave no record (CWE-778). Outside the host gate and
		// basicAuth so a refused attach is recorded too.
		terminal.AttachLog(slog.Default(), clientIP),
		httpserver.SecurityHeaders(
			httpserver.WithCSP(cspPolicy),
			// The terminal renders clickable OSC 8 hyperlinks straight out
			// of untrusted SESSION_CMD output, so a session can be induced
			// to open an attacker page; COOP severs window.opener
			// independently of the vendored UI's own rel="noopener".
			httpserver.WithCOOP("same-origin"),
			httpserver.WithReferrerPolicy("same-origin"),
			httpserver.WithPermissionsPolicy("camera=(), microphone=(), geolocation=()"),
		),
		// Precedes basicAuth (a disallowed host never reaches credential
		// evaluation) and crossOrigin (rebinding makes Origin and Host agree,
		// defeating the origin check alone).
		cfg.hostPolicy.Middleware(),
		// Directly below the host check and above exceptHealthz's path
		// match, where CanonicalPaths' docs place it, so a non-canonical
		// path answers 400 before the login check.
		httpserver.CanonicalPaths(errorResponder),
		// Inside Logging (a silent throttle on a remote shell is the wrong
		// trade) and inside the host gate (a rebinding page's guesses can't
		// use up the limit of the operator's own address).
		authMW,
		// httpserver.CrossOrigin exempts GET/HEAD/OPTIONS/TRACE, and a
		// WebSocket handshake is a GET, so this layer never covers /ws — the
		// cross-origin gate there is entirely the engine's.
		crossOrigin(cfg.hostPolicy),
	)
	return handler, nil
}

const (
	fontAssetPrefix    = "vendor/fonts/"
	fingerprintedAsset = "public, max-age=31536000, immutable"
	revalidatedAsset   = "no-cache, must-revalidate"
)

// staticCacheControl is the per-asset Cache-Control policy for
// httpserver.StaticHandler. Asset paths arrive normalized, no leading slash.
//
// Reading the hash off the NAME rather than trusting the directory is what makes
// dropping scripts/font-fingerprint.sh degrade to revalidation instead of to a
// stale face, and it keeps the unhashed licence texts beside the fonts out of a
// year-long promise.
func staticCacheControl(assetPath string) string {
	if strings.HasPrefix(assetPath, fontAssetPrefix) && fingerprintedName(path.Base(assetPath)) {
		return fingerprintedAsset
	}
	return revalidatedAsset
}

// fingerprintedName reports whether name carries the `<stem>.<8 lowercase hex>.<ext>`
// hash scripts/font-fingerprint.sh stamps.
func fingerprintedName(name string) bool {
	ext := path.Ext(name)
	if ext == "" {
		return false
	}
	stem := strings.TrimSuffix(name, ext)
	hash := path.Ext(stem)
	if len(hash) != 9 { // a dot plus eight hex digits
		return false
	}
	for _, r := range hash[1:] {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

// sessionFactory returns the per-session handler factory the manager calls
// for each new session. The id is bound through terminal.LogID rather than
// raw because it doubles as the /ws attach and resume capability token, and
// AUTH_PASSWORD is optional (CWE-532).
func sessionFactory(cfg *config) func(terminal.SessionID) *terminal.Handler {
	return func(id terminal.SessionID) *terminal.Handler {
		opts := []terminal.Option{
			terminal.WithLogger(slog.Default().With("session", terminal.LogID(id))),
			// SESSION_CMD is operator-supplied and whitespace-split, so an
			// argv carrying a token is plausible; the startup line stays the
			// one authoritative record of what runs.
			terminal.WithCommandLogValue("[redacted]"),
			// A program picks an SGR colour SLOT and can't know what RGB
			// this terminal resolves it to, so the terminal holds the
			// legibility floor. 4.5 is the WCAG AA floor for body text;
			// backgrounds and default foregrounds are never touched.
			terminal.WithMinimumContrast(4.5),
		}
		// Omitted, not defaulted, when unset: the engine's own default then
		// applies, so a future change to it reaches this app unmodified.
		if cfg.scrollback != nil {
			opts = append(opts, terminal.WithScrollbackCapacity(*cfg.scrollback))
		}
		if cfg.workDir != "" {
			opts = append(opts, terminal.WithWorkDir(cfg.workDir))
		}
		return terminal.NewHandler(cfg.command, opts...)
	}
}

// warnIfPID1 reports that no container init is present. Orphan reaping is
// the init's job: a child SESSION_CMD forks can outlive its parent, the
// kernel reparents it onto PID 1, and os/exec waits only for children this
// process started — so at PID 1, every orphan is a zombie for the
// container's lifetime, worsened by the engine's own session reaping.
func warnIfPID1() {
	if os.Getpid() != 1 {
		return
	}
	slog.Warn("running as PID 1 with no container init; processes orphaned by a session will accumulate as zombies for the container's lifetime",
		"hint", "start the image with `docker run --init`, or set `init: true` on the compose service")
}

// warnIfExposed logs a prominent warning when the server is reachable beyond
// loopback without authentication — an unauthenticated remote shell. A blank
// password never gets here: loadConfig refuses it.
//
// A portless LISTEN_ADDR is classified as a bare host rather than left
// unrecognized, so a portless loopback stays silent. Fail-public otherwise.
// The warning omits the address, which a miswired variable could fill with a
// credential.
func warnIfExposed(addr string, password masked.Secret) {
	class := httpserver.ClassifyBind(addr)
	if class == httpserver.BindInvalid {
		class = httpserver.ClassifyBindHost(addr)
	}
	if class == httpserver.BindLoopback {
		return
	}
	if password.IsZero() {
		slog.Warn("LISTEN_ADDR is a non-loopback address and there is NO authentication",
			"risk", "anyone who can reach this address gets an interactive shell",
			"fix", "set AUTH_PASSWORD, bind 127.0.0.1, or front with an authenticating reverse proxy")
	}
}

// crossOrigin refuses, with the cross_origin_refused envelope, every unsafe
// write that does not prove it came from the page's own origin. EveryWrite
// because the browser's credential for a write is HTTP Basic or network
// position, never a cookie. Over plain HTTP to a non-loopback address the browser sends
// no Sec-Fetch-Site, so such a write passes only by an Origin equal to its own
// origin on a Host that hosts lists, so with ALLOWED_HOSTS unset none passes.
func crossOrigin(hosts *httpserver.HostPolicy) httpserver.Middleware {
	return func(next http.Handler) http.Handler {
		return httpserver.CrossOrigin(next, errorResponder, httpserver.CrossOriginConfig{EveryWrite: true, Hosts: hosts})
	}
}

// exceptHealthz lets a request for exactly healthzPath bypass mw, so an uptime
// prober needs no login and never counts as a failed one. It
// matches the decoded path, so an escaped alias such as /heal%74hz, the same
// URI (RFC 3986 section 6.2.2.2), is exempt too.
func exceptHealthz(mw httpserver.Middleware) httpserver.Middleware {
	return func(next http.Handler) http.Handler {
		guarded := mw(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == healthzPath {
				next.ServeHTTP(w, r)
				return
			}
			guarded.ServeHTTP(w, r)
		})
	}
}

// The limit on wrong passwords, for one client address (an IPv6 /64) and for
// all of them together. An address that signed in within loginTrustWindow is
// not held up by the wrong passwords of others. docs/configuration.md states it.
const (
	wrongLoginsPerClient = 10
	wrongLoginsOverall   = 60
	wrongLoginWindow     = 15 * time.Minute
	wrongLoginClients    = 10000
	loginTrustedClients  = 16
	loginTrustWindow     = 7 * 24 * time.Hour
)

// knownBrowserCookie names a browser that has signed in since the server
// started. It opens nothing: it only gives that browser a limit of its own
// before its address's, so guesses from that address (a shared proxy, a page in
// another tab) cannot lock its owner out. A thief gains ten guesses with it.
// Strict, because a link on a hostile page can carry a wrong user name and
// password.
const knownBrowserCookie = "web_terminal_known_browser"

// terminalCookie opens the WebSocket route for a browser that has logged in.
// WebKit sends no Basic credentials with a WebSocket (webkit.org/b/80362), so
// without it Safari shows the page and no terminal ever connects. It stands in
// for the password there and nowhere else, ends with the browser, and is refused
// after terminalCookieLife. Alone it opens nothing: a connection also needs the
// session id, which only the password gives out.
const (
	terminalCookie     = "web_terminal_login"
	terminalCookieLife = 7 * 24 * time.Hour
)

// basicAuthGate checks the configured Basic credential pair and limits how
// often a client may be wrong.
type basicAuthGate struct {
	addresses      *httpserver.FailureLimiter
	browsers       *httpserver.FailureLimiter // keyed by browser id, an IPv6 address in form only
	verifyUser     httpserver.StaticTokenVerifier
	verifyPass     httpserver.StaticTokenVerifier
	trustedProxies proxies
	cookieKey      [sha256.Size]byte
}

// newBasicAuthGate builds the gate, hashing both values once (SHA-256,
// constant-time compare) so per-request work hashes only what the client
// sent. An empty configured value fails CLOSED.
func newBasicAuthGate(username, password string, trustedProxies proxies) (*basicAuthGate, error) {
	limits := httpserver.FailureLimits{
		PerKey:        wrongLoginsPerClient,
		PerKeyWindow:  wrongLoginWindow,
		Global:        wrongLoginsOverall,
		GlobalWindow:  wrongLoginWindow,
		MaxKeys:       wrongLoginClients,
		TrustPerGroup: loginTrustedClients,
		TrustWindow:   loginTrustWindow,
	}
	addresses, err := httpserver.NewFailureLimiter(limits)
	if err != nil {
		return nil, err
	}
	limits.Global, limits.GlobalWindow, limits.IPv6Prefix = 0, 0, 128
	browsers, err := httpserver.NewFailureLimiter(limits)
	if err != nil {
		return nil, err
	}
	g := &basicAuthGate{
		addresses:      addresses,
		browsers:       browsers,
		verifyUser:     httpserver.NewStaticTokenVerifier(username),
		verifyPass:     httpserver.NewStaticTokenVerifier(password),
		trustedProxies: trustedProxies,
	}
	_, _ = rand.Read(g.cookieKey[:]) // never fails: crypto/rand ends the process instead
	return g, nil
}

// presentsValidCredentials reports whether r carries Basic credentials
// matching the configured pair. A missing header, wrong scheme, or bad
// encoding reports false — same answer as wrong credentials.
func (g *basicAuthGate) presentsValidCredentials(r *http.Request) bool {
	u, p, ok := r.BasicAuth()
	// Evaluate both before combining so a rejection's duration never reveals
	// which credential was wrong.
	userOK := g.verifyUser.Verify(u)
	passOK := g.verifyPass.Verify(p)
	return ok && userOK && passOK
}

// knownBrowser returns the id in r's cookie when this gate sealed it.
func (g *basicAuthGate) knownBrowser(r *http.Request) (netip.Addr, bool) {
	value, ok := g.sealed(r, knownBrowserCookie)
	if !ok {
		return netip.Addr{}, false
	}
	id, err := netip.ParseAddr(value)
	return id, err == nil
}

// mayOpenTerminal reports whether r is a WebSocket request with a live
// terminalCookie. A request that carries a user name and password is judged by
// them alone.
func (g *basicAuthGate) mayOpenTerminal(r *http.Request) bool {
	if _, _, sent := r.BasicAuth(); sent || r.URL.Path != terminal.WSPath {
		return false
	}
	value, ok := g.sealed(r, terminalCookie)
	if !ok {
		return false
	}
	until, err := strconv.ParseInt(value, 10, 64)
	return err == nil && time.Now().Unix() < until
}

// cookieName is cookie's name in r's browser. Browsers keep cookies apart by
// host name and not by port, so the port goes into the name: two servers at one
// host name would otherwise overwrite each other's.
func cookieName(r *http.Request, cookie string) string {
	_, port, err := net.SplitHostPort(r.Host)
	if n, perr := strconv.ParseUint(port, 10, 16); err == nil && perr == nil {
		return cookie + "_" + strconv.FormatUint(n, 10)
	}
	return cookie
}

// sealed returns the value of the first cookie in r that this gate sealed as
// cookie. A neighbouring host name can plant another one of the same name.
func (g *basicAuthGate) sealed(r *http.Request, cookie string) (string, bool) {
	for _, c := range r.CookiesNamed(cookieName(r, cookie)) {
		if value, ok := g.unseal(cookie, c.Value); ok {
			return value, true
		}
	}
	return "", false
}

// seal signs value for one cookie of this server run. The name goes into the
// signature, so one cookie's value is worth nothing in the other.
func (g *basicAuthGate) seal(cookie, value string) string {
	mac := hmac.New(sha256.New, g.cookieKey[:])
	_, _ = mac.Write([]byte(cookie + "=" + value))
	return value + "/" + hex.EncodeToString(mac.Sum(nil))
}

// unseal returns the value that seal signed for cookie.
func (g *basicAuthGate) unseal(cookie, sealed string) (string, bool) {
	value, _, _ := strings.Cut(sealed, "/")
	return value, hmac.Equal([]byte(sealed), []byte(g.seal(cookie, value)))
}

// throttled asks the limit about a request that carries a user name and a
// password, and writes the 429 when the client was wrong too often. The answer
// is the same for the right pair, or a guesser would read it from the
// difference. A request without a pair is no guess: it gets the 401 that opens
// the browser's sign-in window.
func (g *basicAuthGate) throttled(w http.ResponseWriter, r *http.Request, valid bool) bool {
	if _, _, sent := r.BasicAuth(); !sent {
		return false
	}
	client := httpserver.ResolveClient(r, g.trustedProxies.live()...)
	browser, known := g.knownBrowser(r)
	var throttled bool
	var wait time.Duration
	if known {
		throttled, _ = g.browsers.Decide(browser, !valid)
	}
	// A browser over its own limit still has its address's: whoever stole its
	// cookie must not be able to block it.
	if !known || throttled {
		throttled, wait = g.addresses.Decide(client.IP, !valid)
	}
	if throttled {
		w.Header().Set("Retry-After", strconv.Itoa(max(1, int(math.Ceil(wait.Seconds())))))
		errorResponder(w, r, http.StatusTooManyRequests, "too_many_auth_failures",
			"too many failed authentication attempts. Check the credentials in AUTH_USERNAME/AUTH_PASSWORD")
		return true
	}
	if valid {
		g.addresses.MarkGood("login", client.IP)
		// The page asks for its sessions before it connects to one.
		if r.URL.Path == terminal.SessionsPath || strings.HasPrefix(r.URL.Path, terminal.SessionsSubtreePath) {
			// The engine forbids storing its answers; a refusal on the way to it
			// carries the cookie too.
			w.Header().Set("Cache-Control", "no-store")
			http.SetCookie(w, &http.Cookie{ //nolint:gosec // G124: Secure is a variable here, see below
				Name:  cookieName(r, terminalCookie),
				Value: g.seal(terminalCookie, strconv.FormatInt(time.Now().Add(terminalCookieLife).Unix(), 10)),
				Path:  terminal.WSPath, HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: client.ForwardedHTTPS,
			})
		}
		// Only with the page: a shared cache may keep the fonts.
		if !known && r.URL.Path == "/" {
			var id [16]byte
			_, _ = rand.Read(id[:])
			// The server itself speaks plain HTTP, where a browser drops a
			// Secure cookie, so only a trusted proxy's HTTPS sets it.
			http.SetCookie(w, &http.Cookie{ //nolint:gosec // G124: Secure is a variable here, see above
				Name: cookieName(r, knownBrowserCookie), Value: g.seal(knownBrowserCookie, netip.AddrFrom16(id).String()), Path: "/",
				MaxAge: int((180 * 24 * time.Hour).Seconds()), HttpOnly: true, SameSite: http.SameSiteStrictMode,
				Secure: client.ForwardedHTTPS,
			})
		}
	}
	return false
}

// middleware gates every request behind the configured Basic credentials,
// answering 401 with a challenge on failure. The browser caches credentials
// after page load and replays them on the same-origin WebSocket handshake,
// except WebKit, which terminalCookie serves.
func (g *basicAuthGate) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		valid := g.presentsValidCredentials(r)
		if g.throttled(w, r, valid) {
			return
		}
		if !valid && !g.mayOpenTerminal(r) {
			httpserver.SetChallenge(w.Header(), httpserver.Challenge{Scheme: "Basic", Params: []httpserver.AuthParam{
				{Name: "realm", Value: "web-terminal"},
				{Name: "charset", Value: "UTF-8"},
			}})
			errorResponder(w, r, http.StatusUnauthorized, "unauthorized", "missing or invalid credentials")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// cspTemplate is the Content-Security-Policy for every response; its two %s
// take the script-src and style-src hash tokens of the served index.html.
// script-src pins the importmap, which cannot be external (HTML "prepare the
// script element", WICG/import-maps#235). style-src needs no 'unsafe-inline':
// the renderer styles through CSSOM setters, which style-src does not govern.
const cspTemplate = "default-src 'self'; " +
	"script-src 'self' %s; " +
	"style-src 'self' %s; " +
	"img-src 'self' data:; font-src 'self'; connect-src 'self'; " +
	"frame-ancestors 'none'; base-uri 'none'; object-src 'none'; " +
	"form-action 'none'"

// buildCSPPolicy assembles the CSP from index.html's one inline <script> (the
// importmap) and one inline <style>. It fails loud, rather than degrading to
// 'unsafe-inline' or admitting a second inline script, when either count is not one.
func buildCSPPolicy(sub fs.FS) (string, error) {
	html, err := fs.ReadFile(sub, "index.html")
	if err != nil {
		return "", fmt.Errorf("buildCSPPolicy: read index.html: %w", err)
	}
	scriptHashes := httpserver.InlineScriptHashes(html)
	if len(scriptHashes) != 1 {
		return "", fmt.Errorf(
			"buildCSPPolicy: want exactly one inline <script> block (the importmap) in index.html, found %d",
			len(scriptHashes),
		)
	}
	styleHashes := httpserver.InlineStyleHashes(html)
	if len(styleHashes) != 1 {
		return "", fmt.Errorf(
			"buildCSPPolicy: want exactly one inline <style> block in index.html, found %d",
			len(styleHashes),
		)
	}
	return fmt.Sprintf(cspTemplate, scriptHashes[0], styleHashes[0]), nil
}
