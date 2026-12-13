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
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"path"
	"strings"
	"syscall"
	"time"

	"github.com/cplieger/go/envx/v3"
	"github.com/cplieger/go/health/v2"
	"github.com/cplieger/go/httpserver/v3"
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
// the path WithProbeLogLevel quiets, the one path the login exempts, and one of
// the two prefixes the canonical-path guard covers.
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

// parseTrustedProxies reads a comma-separated CIDR/IP list into the
// trusted-proxy set the access log's client-IP resolver consults.
//
// Lenient: a malformed entry is skipped rather than disabling proxy
// awareness entirely. Never fails open — unset yields nil, so ClientIP
// ignores X-Forwarded-For and logs the unspoofable socket peer.
func parseTrustedProxies(key string) []netip.Prefix {
	v := os.Getenv(key)
	if v == "" {
		return nil
	}
	prefixes, invalid := httpserver.ParseCIDRs(strings.Split(v, ","))
	if len(invalid) > 0 {
		// Count-only: a compose interpolation mistake could put a credential
		// on this variable, so the rejected entries never reach the log.
		slog.Warn("ignoring malformed "+key+" entries; using the valid proxy set",
			"invalid_count", len(invalid),
			"hint", "each entry must be a CIDR (e.g. 10.0.0.0/8) or a bare IP (e.g. 192.168.1.5)")
	}
	return prefixes
}

// parseAllowedHosts reads the comma-separated ALLOWED_HOSTS list into a
// httpserver.HostPolicy. Closes the DNS-rebinding hole an origin check alone
// leaves open: rebinding makes Origin and Host agree (CWE-346). The same policy
// is the list crossOrigin admits a plain-HTTP write's own origin by. Unset
// yields an inactive policy; all-malformed yields an active empty policy
// (deny-all but loopback).
func parseAllowedHosts(key string) *httpserver.HostPolicy {
	policy, invalid := httpserver.ParseHostList(strings.Split(os.Getenv(key), ","),
		httpserver.WithLoopbackExempt(true),
		httpserver.WithHostResponder(errorResponder))
	if len(invalid) > 0 {
		// Count-only, like parseTrustedProxies: a mis-expanded variable could
		// carry a credential.
		slog.Warn("dropping malformed "+key+" entries; they cannot match any browser-sent Host",
			"invalid_count", len(invalid),
			"hint", "use bare hostnames or IPs only (no scheme, path, or CIDR), e.g. localhost,192.168.1.5,term.example.com; a lone port like :7681 belongs in LISTEN_ADDR")
	}
	if policy.Active() && policy.Size() == 0 {
		slog.Warn(key+" has no usable entries; rejecting every non-loopback request (fail closed)",
			"hint", "fix the entries listed in the preceding warning to restore browser access")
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
	trustedProxies []netip.Prefix
	idleReaper     time.Duration
	// persistScrollback lets the browser keep recent scrollback in
	// localStorage so a reloaded/discarded tab resumes with a delta. ON by
	// default; static_persist.go carries the rest.
	persistScrollback bool
}

// optionalSecret reads key through envx.Secret, its KEY_FILE companion
// included; unset is the zero secret, any other failure an error.
func optionalSecret(key envx.Key) (masked.Secret, error) {
	v, err := envx.Secret(key)
	if _, missing := errors.AsType[*envx.MissingError](err); missing {
		return masked.Secret{}, nil
	}
	return v, err
}

// loadConfig parses and validates the environment. Returns an error rather
// than exiting: run owns every failure path, main owns the single exit.
func loadConfig() (config, error) {
	c := config{
		addr:           listenAddr(),
		command:        strings.Fields(cmp.Or(envx.String("SESSION_CMD"), defaultCmd)),
		workDir:        os.Getenv("WORK_DIR"),
		username:       cmp.Or(envx.String("AUTH_USERNAME"), defaultUsername),
		trustedProxies: parseTrustedProxies("TRUSTED_PROXIES"),
		hostPolicy:     parseAllowedHosts("ALLOWED_HOSTS"),
		// PERSIST_SCROLLBACK is the opt-OUT; see static_persist.go.
		persistScrollback: true,
	}
	if len(c.command) == 0 {
		return config{}, errors.New("SESSION_CMD is empty")
	}
	password, err := optionalSecret("AUTH_PASSWORD")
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
		applyIntEnv(terminal.ScrollbackEnvVar, 0, &scrollbackLines),
		applyDurationEnv("IDLE_TIMEOUT", &c.idleReaper),
		applyBoolEnv("PERSIST_SCROLLBACK", &c.persistScrollback),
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
			slog.Warn(terminal.ScrollbackEnvVar+" is below the depth demand-paged history needs; using the minimum",
				"lines", capacity)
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

// checkWorkDir refuses a WORK_DIR that is not a directory this process can
// enter. Its error names the key and the shape but never the path,
// which a miswired variable could fill with a credential (CWE-532).
func checkWorkDir(dir string) error {
	fi, err := os.Stat(dir)
	switch {
	// Three shapes, three remedies: one message for all three would tell an
	// operator with an unreadable mount to add a mount already there.
	case errors.Is(err, fs.ErrNotExist):
		return errors.New("WORK_DIR does not exist")
	case err != nil:
		return workDirUnreadable(errors.Unwrap(err))
	// The engine sets cmd.Dir here, so a regular file passes startup and fails
	// only when the PTY child can't spawn on first connect.
	case !fi.IsDir():
		return errors.New("WORK_DIR is not a directory")
	}
	if errno := searchErrno(dir); errno != nil {
		return workDirUnreadable(errno)
	}
	return nil
}

// workDirUnreadable takes the errno alone: the *fs.PathError around it quotes
// the path.
func workDirUnreadable(errno error) error {
	return fmt.Errorf("WORK_DIR is not readable: %w", errno)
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
	logLevel, logLevelOK := slogx.ParseLevel(envx.String("LOG_LEVEL"), slog.LevelInfo)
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
	warnIfNoAllowedHosts(cfg.hostPolicy, cfg.password)

	// Each session gets its own PTY-backed handler.
	mgrOpts := []terminal.ManagerOption{
		terminal.WithManagerLogger(slog.Default()),
		terminal.WithErrors(terminal.ErrorResponder(errorResponder)),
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
	baseCtx, cancelBase := context.WithCancel(context.Background())
	defer cancelBase()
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
		"auth", !cfg.password.IsZero(), "idle_reaper", cfg.idleReaper)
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

// listen binds LISTEN_ADDR. The net errors of a bind, and of the listener's
// later Accept and Close, quote the address, which a miswired variable could
// fill with a credential (CWE-532), so every error this listener yields names
// the key and a fixed reason instead.
func listen(ctx context.Context, addr string) (net.Listener, error) {
	ln, err := bind(ctx, addr)
	if err != nil {
		return nil, listenFailure(ctx, err)
	}
	return valueFreeListener{ln}, nil
}

// bind is the socket bind listen wraps, a variable so a test can hand the
// wrapper a listener whose errors quote an address.
var bind = func(ctx context.Context, addr string) (net.Listener, error) {
	return httpserver.Listen(ctx, httpserver.ListenSetting{Name: "LISTEN_ADDR", Addr: addr})
}

func listenFailure(ctx context.Context, err error) error {
	return fmt.Errorf("cannot listen on LISTEN_ADDR: %s", listenFailureReason(ctx, err))
}

func listenFailureReason(ctx context.Context, err error) string {
	// A signal racing a real bind failure must not hide the reason a restart
	// would fail again.
	if httpserver.CausedByCancellation(ctx, err) {
		return "interrupted before the listener was bound"
	}
	if errors.Is(err, syscall.EADDRINUSE) {
		return "port already in use"
	}
	if dnsErr, ok := errors.AsType[*net.DNSError](err); ok {
		switch {
		case dnsErr.IsTimeout:
			return "the host lookup timed out"
		case dnsErr.IsTemporary:
			return "the host lookup failed temporarily"
		}
		return "the host or port does not resolve"
	}
	if addrErr, ok := errors.AsType[*net.AddrError](err); ok {
		return addrErr.Err // a fixed phrase such as "missing port in address"; Addr holds the value
	}
	return errnoOr(err, "the address cannot be bound")
}

// errnoOr returns the errno err wraps, whose text carries no address, or
// fallback.
func errnoOr(err error, fallback string) string {
	if errno, ok := errors.AsType[syscall.Errno](err); ok {
		return errno.Error()
	}
	return fallback
}

// valueFreeListener restates Accept and Close errors without the
// *net.OpError's address. net/http prints an Accept error through
// WithSlogErrorLog while it retries, Serve returns the last one, and Shutdown
// returns Close's.
type valueFreeListener struct{ net.Listener }

func (l valueFreeListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		return nil, newListenerError("accept", err)
	}
	return c, nil
}

func (l valueFreeListener) Close() error {
	if err := l.Listener.Close(); err != nil {
		return newListenerError("close", err)
	}
	return nil
}

// listenerError is a listener error whose text is LISTEN_ADDR, the operation
// and a fixed reason. It keeps the net.Error verdicts, because net/http's
// accept loop retries only an error whose Temporary reports true.
type listenerError struct {
	err                error
	text               string
	timeout, temporary bool
}

func newListenerError(op string, err error) *listenerError {
	e := &listenerError{
		err:  err,
		text: "LISTEN_ADDR listener " + op + " failed: " + errnoOr(err, "the listener reported an error"),
	}
	if errors.Is(err, net.ErrClosed) {
		e.text = "LISTEN_ADDR listener " + op + " failed: the listener is closed"
	}
	if ne, ok := errors.AsType[net.Error](err); ok {
		//nolint:staticcheck // SA1019: net/http's accept loop still branches on Temporary.
		e.timeout, e.temporary = ne.Timeout(), ne.Temporary()
	}
	return e
}

func (e *listenerError) Error() string   { return e.text }
func (e *listenerError) Unwrap() error   { return e.err }
func (e *listenerError) Timeout() bool   { return e.timeout }
func (e *listenerError) Temporary() bool { return e.temporary }

// sessionCreateGate throttles session creation in aggregate, because each
// admitted POST forks a PTY: a burst of six absorbs a user opening several tabs
// at once, and one token a second bounds sustained churn. Other methods on the
// sessions path pass through without spending a token.
func sessionCreateGate() httpserver.Middleware {
	return httpserver.RateLimiter(6, time.Second,
		httpserver.WithRateLimitWhen(func(r *http.Request) bool {
			return r.Method == http.MethodPost && r.URL.Path == terminal.SessionsPath
		}),
		httpserver.WithRateLimitError("rate_limited", "session creation rate exceeded"),
		httpserver.WithRateLimitResponder(errorResponder),
	)
}

// newHandler assembles the HTTP handler: the route mux wrapped in the
// middleware chain (logging, panic recovery, security headers, host
// allowlist, auth throttle, basic auth, cross-origin protection,
// canonical-path guard, routes). Session handlers are passed in so a test can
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
	var authMW, authThrottleMW httpserver.Middleware
	if !cfg.password.IsZero() {
		gate := newBasicAuthGate(cfg.username, cfg.password.Reveal())
		// Bounds the guessing RATE against the single static AUTH_PASSWORD:
		// only a request about to be REFUSED draws a token, so a valid
		// credential is never throttled.
		authThrottleMW = exceptHealthz(httpserver.FailedAuthRateLimit(
			func(r *http.Request) bool { return !gate.presentsValidCredentials(r) },
			"too many failed authentication attempts. Check the credentials in AUTH_USERNAME/AUTH_PASSWORD",
		))
		authMW = exceptHealthz(gate.middleware)
	}

	// Outermost first, nil entries skipped. Recoverer sits inside Logging so
	// a recovered request logs its 500 rather than the default 200.
	handler := httpserver.Chain(mux,
		httpserver.Logging(httpserver.WithLogger(slog.Default()), httpserver.WithProbeLogLevel(healthzPath), httpserver.WithClientIP(cfg.trustedProxies...),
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
		// Outside the host gate so a rejected Host still leaves a record; see
		// wsAttachLog.
		wsAttachLog(cfg.trustedProxies),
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
		// Inside Logging (a silent throttle on a remote shell is the wrong
		// trade) and inside the host gate (a rebinding probe can't drain the
		// bucket meant for the real operator).
		authThrottleMW,
		authMW,
		// httpserver.CrossOrigin exempts GET/HEAD/OPTIONS/TRACE, and a
		// WebSocket handshake is a GET, so this layer never covers /ws — the
		// cross-origin gate there is entirely the engine's.
		crossOrigin(cfg.hostPolicy),
		// Innermost: an unauthenticated or cross-origin caller learns
		// nothing about route spelling.
		canonicalPathGuard(healthzPath, terminal.SessionsPath),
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

// wsAttachMsg is the /ws attach record's message, named so a test can pin it
// without a second copy of the literal.
const wsAttachMsg = "terminal attach attempt"

// wsAttachLog records one line per /ws UPGRADE attempt. The access logger
// skips admitted streams (WithSkipUpgrades) and nothing else logs an attach,
// so without this, presenting the session capability token leaves no record
// at all (CWE-778). Logged at request start so a rejected Host or an
// unknown-session close is recorded too.
func wsAttachLog(trustedProxies []netip.Prefix) httpserver.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == terminal.WSPath && isWebSocketUpgrade(r) {
				slog.Info(wsAttachMsg,
					"session", terminal.LogID(terminal.SessionID(r.URL.Query().Get("session"))),
					"client_ip", httpserver.ClientIP(r, trustedProxies...),
					"request_id", httpserver.RequestIDFromContext(r.Context()))
			}
			next.ServeHTTP(w, r)
		})
	}
}

// isWebSocketUpgrade is wsAttachLog's ATTEMPT predicate — a different
// question from the access log's ended-as-a-stream check. This asks before
// the handshake runs, since the capability token is in the query string and
// a malformed handshake must still leave its audit record.
func isWebSocketUpgrade(r *http.Request) bool {
	return headerHasToken(r, "Upgrade", "websocket") &&
		headerHasToken(r, "Connection", "upgrade")
}

// headerHasToken reports whether a comma-separated header names token, case-insensitively.
func headerHasToken(r *http.Request, name, token string) bool {
	for _, v := range r.Header.Values(name) {
		for opt := range strings.SplitSeq(v, ",") {
			if strings.EqualFold(strings.TrimSpace(opt), token) {
				return true
			}
		}
	}
	return false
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

// warnIfNoAllowedHosts warns when ALLOWED_HOSTS is unset or blank, the case in
// which crossOrigin refuses a plain-HTTP LAN write. DNS rebinding rides the
// victim's browser, so it reaches even a loopback or LAN bind; AUTH_PASSWORD
// blocks it (the attacker's page can't present the credentials), so only the
// unauthenticated posture names it.
func warnIfNoAllowedHosts(hosts *httpserver.HostPolicy, password masked.Secret) {
	if hosts.Active() {
		return
	}
	const hint = "set ALLOWED_HOSTS to the exact hostnames/IPs you browse to (e.g. localhost,192.168.1.5,term.example.com); HTTPS and localhost need no list"
	if password.IsZero() {
		slog.Warn("ALLOWED_HOSTS is unset or blank and no AUTH_PASSWORD is set; any Host header is accepted, leaving DNS rebinding open even on loopback binds, and every write over plain HTTP to a LAN address or name will be refused",
			"hint", hint+"; or set AUTH_PASSWORD against DNS rebinding")
		return
	}
	slog.Warn("ALLOWED_HOSTS is unset or blank; every write over plain HTTP to a LAN address or name, such as opening a terminal, will be refused",
		"hint", hint)
}

// warnIfExposed logs a prominent warning when the server is reachable beyond
// loopback without authentication — an unauthenticated remote shell.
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
	switch {
	case password.IsZero():
		slog.Warn("LISTEN_ADDR is a non-loopback address and there is NO authentication",
			"risk", "anyone who can reach this address gets an interactive shell",
			"fix", "set AUTH_PASSWORD, bind 127.0.0.1, or front with an authenticating reverse proxy")
	case strings.TrimSpace(password.Reveal()) == "":
		slog.Warn("LISTEN_ADDR is a non-loopback address and AUTH_PASSWORD is whitespace-only",
			"risk", "a blank/whitespace password provides negligible protection for a remote shell",
			"fix", "set a strong AUTH_PASSWORD or front with an authenticating reverse proxy")
	}
}

// crossOrigin refuses, with the cross_origin_refused envelope, every unsafe
// write that does not prove it came from the page's own origin. EveryWrite
// because the browser's credential here is HTTP Basic or network position,
// never a cookie. Over plain HTTP to a non-loopback address the browser sends
// no Sec-Fetch-Site, so such a write passes only by an Origin equal to its own
// origin on a Host that hosts lists; an inactive policy (ALLOWED_HOSTS unset)
// refuses it.
func crossOrigin(hosts *httpserver.HostPolicy) httpserver.Middleware {
	return func(next http.Handler) http.Handler {
		return httpserver.CrossOrigin(next, errorResponder, httpserver.CrossOriginConfig{EveryWrite: true, Hosts: hosts})
	}
}

// exceptHealthz lets a request for exactly healthzPath bypass mw, so an uptime
// prober needs no login and never draws from the failed-login bucket. Another
// spelling of the path still meets mw, and canonicalPathGuard refuses it after.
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

// basicAuthGate holds the two constant-time verifiers for the configured
// Basic credential pair. One parse serves both the throttle and the auth
// check, so they can't drift on how a missing header is read.
type basicAuthGate struct {
	verifyUser httpserver.StaticTokenVerifier
	verifyPass httpserver.StaticTokenVerifier
}

// newBasicAuthGate builds the gate, hashing both values once (SHA-256,
// constant-time compare) so per-request work hashes only what the client
// sent. An empty configured value fails CLOSED.
func newBasicAuthGate(username, password string) *basicAuthGate {
	return &basicAuthGate{
		verifyUser: httpserver.NewStaticTokenVerifier(username),
		verifyPass: httpserver.NewStaticTokenVerifier(password),
	}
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

// middleware gates every request behind the configured Basic credentials,
// answering 401 with a challenge on failure. The browser caches credentials
// after page load and replays them on the same-origin WebSocket handshake.
func (g *basicAuthGate) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !g.presentsValidCredentials(r) {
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

// canonicalPathRefusal is the guard's response message, a const so a test
// can pin the wording; the catalog's non_canonical_path remediation says what
// to send instead. Echoes no part of the request, since net/http accepts up
// to MaxHeaderBytes of request line.
const canonicalPathRefusal = "request path is not canonical; this route refuses rather than redirecting"

// canonicalPathGuard refuses a request whose path is not the spelling
// http.ServeMux will route, when the cleaned path falls under one of
// prefixes. ServeMux answers 307 on a cleaned-path mismatch, and to a client
// that does not follow redirects (curl without -L, an uptime monitor) a 307
// reads as success, so a probe would pass having never consulted readiness.
// Out of scope: the static mount (a browser follows the redirect) and /ws (a
// 3xx handshake already fails).
func canonicalPathGuard(prefixes ...string) httpserver.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// EscapedPath is what ServeMux itself cleans, so this verdict is
			// exactly "would the mux answer 307 here?" — the decoded
			// r.URL.Path would also refuse encoded dot segments ServeMux
			// does not redirect.
			clean, canonical := httpserver.CanonicalRequestPath(r.URL.EscapedPath())
			if !canonical && pathUnderAny(clean, prefixes) {
				errorResponder(w, r, http.StatusBadRequest, "non_canonical_path", canonicalPathRefusal)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// pathUnderAny reports whether clean equals one of prefixes or sits beneath
// it, matching whole path segments (so /api/sessionsfoo is not under
// /api/sessions). Tests the CLEANED path deliberately: a non-canonical
// request carries the wrong prefix by construction.
func pathUnderAny(clean string, prefixes []string) bool {
	for _, p := range prefixes {
		root := strings.TrimSuffix(p, "/")
		if clean == root || strings.HasPrefix(clean, root+"/") {
			return true
		}
	}
	return false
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
