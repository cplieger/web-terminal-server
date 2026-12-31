// Command web-terminal-server is a plain web terminal: a shell in each browser tab, behind the
// sign-in every app of this family has. Ports, accounts, settings and backups come from
// web-terminal-engine/terminalapp; the page is @cplieger/web-terminal-ui's.
//
// SECURITY: this is a remote shell. Whoever may type into a terminal runs commands as the
// user of this server.
package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/cplieger/go/core/slogx"
	"github.com/cplieger/web-terminal-engine/terminalapp"
	"github.com/cplieger/web-terminal-engine/v6/terminal"
)

// version is the build's, set by the linker.
var version = "dev"

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	s := newSettings()
	c := config(s)
	if code, ok := terminalapp.Command(c, args, stdout, stderr); ok {
		return code
	}
	if len(args) > 0 {
		_, _ = io.WriteString(stderr, "usage: web-terminal-server [health | admin | store]\n")
		return 2
	}
	c.Level = slogx.Setup(slogx.Options{Output: stderr})
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	if err := serve(ctx, c, s); err != nil && !errors.Is(err, terminalapp.ErrStopped) {
		slog.Error("app.service.failed", "error", err)
		return 1
	}
	return 0
}

// config describes the app to terminalapp.
func config(s *appSettings) *terminalapp.Config {
	return &terminalapp.Config{
		Program: "web-terminal-server", ID: "senechal", Title: "Web Terminal", Version: version,
		Ports:    terminalapp.Ports{Product: ":7681", Plain: ":7682", Ops: ":7683"},
		Metrics:  http.NotFoundHandler(),
		Sections: s.sections(), Rows: s.rows(), Landed: s.landed,
		Gone: []string{"SESSION_CMD", "WORK_DIR", "IDLE_TIMEOUT", "MAX_SESSIONS", "SCROLLBACK", "PERSIST_SCROLLBACK", "AUTH_USERNAME", "AUTH_PASSWORD", "AUTH_PASSWORD_FILE", "ALLOWED_HOSTS", "TRUSTED_PROXIES", "LOG_LEVEL"},
	}
}

func serve(ctx context.Context, c *terminalapp.Config, s *appSettings) error {
	a, err := terminalapp.Open(ctx, c)
	if err != nil {
		return err
	}
	m := terminal.NewSessionManager(func(terminal.SessionID) *terminal.Handler { return s.shell(a.TerminalOptions()) }, a.ManagerOptions()...)
	err = s.follow(ctx, a.DB(), m)
	if err != nil {
		return errors.Join(err, m.Shutdown(ctx), a.Close(ctx))
	}
	return a.Run(ctx, &terminalapp.Serving{Manager: m, Rows: terminalapp.Rows{Codes: codes()}})
}
