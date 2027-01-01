// Command web-terminal-server is a plain web terminal: a shell in each browser tab, behind the
// sign-in every app of this family has.
//
// SECURITY: this is a remote shell. Whoever may type into a terminal runs commands as the
// user of this server.
package main

import (
	"os"

	"github.com/cplieger/web-terminal-engine/terminalapp"
	"github.com/cplieger/web-terminal-server/internal/app"
)

// version comes with the finished image, which is built and tested before it has one.
var version = terminalapp.BuildVersion()

func main() { os.Exit(app.New(version, page()).Run(os.Args[1:], os.Stdout, os.Stderr)) }
