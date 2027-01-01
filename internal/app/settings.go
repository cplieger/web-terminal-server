package app

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/cplieger/access"
	"github.com/cplieger/go/core/errcode"
	"github.com/cplieger/go/httpwire"
	"github.com/cplieger/go/sqlitestore"
	"github.com/cplieger/go/sqlitestore/settings"
	"github.com/cplieger/go/storewire/settingsapi"
	"github.com/cplieger/web-terminal-engine/terminalapp"
	"github.com/cplieger/web-terminal-engine/v6/terminal"
	"golang.org/x/sys/unix"
)

// What a save answers at a field.
const (
	codeCommandNotFound errcode.Code = "command_not_found"
	codeFolderNotThere  errcode.Code = "folder_not_there"
	codeFolderClosed    errcode.Code = "folder_not_enterable"
)

func refusals() map[errcode.Code]httpwire.Spec {
	refused := func(remediation string) httpwire.Spec {
		return httpwire.Spec{Status: http.StatusUnprocessableEntity, NoEffect: true, Remediation: remediation}
	}
	return map[errcode.Code]httpwire.Spec{
		codeCommandNotFound: refused("The server has no program of this name. Give its full path, or install it in the container."),
		codeFolderNotThere:  refused("There is no such folder on the server. Give the full path of one that is mounted into the container."),
		codeFolderClosed:    refused("The user that the server runs as cannot enter this folder. Change its owner or its mode."),
	}
}

// Text is what a person types into a field, a command or a path.
type Text string

// Bytes bounds Text by the longest path that Linux takes.
func (Text) Bytes() (lo, hi int) { return 0, 4096 }

// Shell is the section "shell": what runs in a new terminal. Whoever changes it runs commands.
type Shell struct {
	// Command is the program with its arguments, each set apart by blanks.
	Command Text `json:"command"`
	// Folder is where it starts, empty for the server's own.
	Folder Text `json:"folder"`
}

// Millis is a length of time in milliseconds, 0 for none.
type Millis int64

// Range bounds Millis by a year.
func (Millis) Range() (lo, hi int64) { return 0, 366 * 24 * 60 * 60 * 1000 }

// Tabs is the section "tabs".
type Tabs struct {
	// EndIdleAfter is how long a terminal stays that no browser has open.
	EndIdleAfter Millis `json:"end_idle_after_ms"`
	// KeptInBrowser says that a browser keeps the last lines of each tab, for a quick start.
	KeptInBrowser bool `json:"kept_in_browser"`
}

// current is what is in force.
type current struct {
	Shell
	guessed bool // the stored Shell does not count, so this one is what it began with
}

// appSettings are the settings that only this app has.
type appSettings struct {
	shellSection *settings.Section[Shell]
	tabs         *settings.Section[Tabs]
	now          atomic.Pointer[current]
	db           *sqlitestore.DB
	m            *terminal.SessionManager
}

func newSettings() *appSettings {
	return &appSettings{
		shellSection: &settings.Section[Shell]{Name: "shell", Default: func() Shell { return Shell{Command: "/bin/bash"} }},
		tabs:         &settings.Section[Tabs]{Name: "tabs", Default: func() Tabs { return Tabs{KeptInBrowser: true} }},
	}
}

func (s *appSettings) sections() []settings.Definition {
	return []settings.Definition{s.shellSection, s.tabs}
}

func (s *appSettings) rows() []settingsapi.Row {
	return []settingsapi.Row{
		&settingsapi.Section[Shell, settingsapi.NoSecrets]{
			Section: s.shellSection, Title: "Shell", SaveRight: access.RightCommands,
			Codes: []errcode.Code{codeCommandNotFound, codeFolderNotThere, codeFolderClosed, settingsapi.CodeRightMissing},
			Rule: func(ctx context.Context, _ sqlitestore.Queryer, f *settingsapi.Findings, _ *Shell, now Shell) error {
				if !terminalapp.May(ctx, access.RightSettings) {
					return &httpwire.Error{Code: settingsapi.CodeRightMissing, Message: `a change of the shell needs the right "settings" too`}
				}
				now.check(f)
				return nil
			},
		},
		&settingsapi.Section[Tabs, settingsapi.NoSecrets]{Section: s.tabs, Title: "Tabs"},
	}
}

func (s Shell) check(f *settingsapi.Findings) {
	if argv := strings.Fields(string(s.Command)); len(argv) == 0 {
		f.Refuse("command", errcode.FieldRequired, "command")
	} else if _, err := exec.LookPath(argv[0]); err != nil {
		f.Refuse("command", codeCommandNotFound, "command")
	}
	if s.Folder == "" {
		return
	}
	switch at, err := os.Stat(string(s.Folder)); {
	case !filepath.IsAbs(string(s.Folder)) || errors.Is(err, os.ErrNotExist) || errors.Is(err, unix.ENOTDIR) || err == nil && !at.IsDir():
		f.Refuse("folder", codeFolderNotThere, "folder")
	case err != nil || searchErrno(string(s.Folder)) != nil:
		f.Refuse("folder", codeFolderClosed, "folder")
	}
}

// follow puts in force what db says, and from here on each save does so for m.
func (s *appSettings) follow(ctx context.Context, db *sqlitestore.DB, m *terminal.SessionManager) error {
	s.db, s.m = db, m
	return s.landed(ctx)
}

func (s *appSettings) landed(ctx context.Context) error {
	return s.db.Read(ctx, func(ctx context.Context, t *sqlitestore.Tx) error {
		shell, sound, err := terminalapp.InForce(ctx, t, s.shellSection)
		if err != nil {
			return err
		}
		tabs, _, err := terminalapp.InForce(ctx, t, s.tabs)
		if err != nil {
			return err
		}
		s.now.Store(&current{Shell: shell, guessed: !sound})
		s.m.SetIdleReaper(time.Duration(tabs.EndIdleAfter) * time.Millisecond)
		s.m.SetKeptInBrowser(tabs.KeptInBrowser)
		return nil
	})
}

// waitsFor says why no terminal can start, nil when one can: none runs another command than the
// one that somebody has chosen.
func (s *appSettings) waitsFor() *terminal.NotReady {
	if now := s.now.Load(); now != nil && !now.guessed {
		return nil
	}
	return &terminal.NotReady{Reason: terminal.NotReadySettings, Message: "somebody has to look at the settings: this version does not take what is stored of the shell"}
}

// shell is a new terminal by the settings of now.
func (s *appSettings) shell(options []terminal.Option) *terminal.Handler {
	now := s.now.Load()
	options = append(options,
		// A command can hold a token among its arguments.
		terminal.WithCommandLogValue("[redacted]"),
		// A program picks a color by its number and does not know what it looks like here. 4.5
		// is what WCAG AA asks of text.
		terminal.WithMinimumContrast(4.5),
	)
	if now.Folder != "" {
		options = append(options, terminal.WithWorkDir(string(now.Folder)))
	}
	return terminal.NewHandler(strings.Fields(string(now.Command)), options...)
}
