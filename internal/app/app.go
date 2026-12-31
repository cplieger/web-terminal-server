// Package app is the plain web terminal: what web-terminal-engine/terminalapp serves, with a
// shell in each terminal and the settings of that shell.
package app

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/cplieger/go/core/slogx"
	"github.com/cplieger/web-terminal-engine/terminalapp"
	"github.com/cplieger/web-terminal-engine/v6/terminal"
	"github.com/cplieger/web-terminal-server/docs"
)

// App is the app before it runs.
type App struct {
	// Config is what terminalapp is told of it.
	Config   *terminalapp.Config
	settings *appSettings
}

// New is the app of this version. page is the built one, nil for none.
func New(version string, page fs.FS) *App {
	s := newSettings()
	return &App{settings: s, Config: &terminalapp.Config{
		Program: "web-terminal-server", ID: "senechal", Title: "Web Terminal", Version: version,
		Ports: terminalapp.Ports{Product: ":7681", Plain: ":7682", Ops: ":7683"},
		Page:  page, PageStyle: "app",
		Schema: docs.OpenAPI, Reference: docs.Reference,
		Sections: s.sections(), Rows: s.rows(), Landed: s.landed,
		Gone: []string{
			"SESSION_CMD", "WORK_DIR", "IDLE_TIMEOUT", "MAX_SESSIONS", "SCROLLBACK", "PERSIST_SCROLLBACK",
			"AUTH_USERNAME", "AUTH_PASSWORD", "AUTH_PASSWORD_FILE", "ALLOWED_HOSTS", "TRUSTED_PROXIES", "LOG_LEVEL",
		},
	}}
}

// Rows are what the app adds to the calls of every terminal app: the codes of its settings.
func Rows() terminalapp.Rows { return terminalapp.Rows{Codes: codes()} }

// Run runs the command that args name, or the server without one, and answers the exit code.
func (a *App) Run(args []string, stdout, stderr io.Writer) int {
	if code, ok := terminalapp.Command(a.Config, args, stdout, stderr); ok {
		return code
	}
	if len(args) > 0 {
		_, _ = io.WriteString(stderr, "usage: web-terminal-server [health | admin | store | version]\n")
		return 2
	}
	a.Config.Level = slogx.Setup(slogx.Options{Output: stderr})
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	if err := a.serve(ctx); err != nil && !errors.Is(err, terminalapp.ErrStopped) {
		slog.Error("app.service.failed", "error", err)
		return 1
	}
	return 0
}

func (a *App) serve(ctx context.Context) error {
	open, err := terminalapp.Open(ctx, a.Config)
	if err != nil {
		return err
	}
	m := terminal.NewSessionManager(func(terminal.SessionID) *terminal.Handler {
		return a.settings.shell(open.TerminalOptions())
	}, append(open.ManagerOptions(), terminal.WithReady(a.settings.waitsFor))...)
	err = a.settings.follow(ctx, open.DB(), m)
	if err != nil {
		return errors.Join(err, m.Shutdown(ctx), open.Close(ctx))
	}
	return open.Run(ctx, &terminalapp.Serving{Manager: m, Rows: Rows()})
}
