//go:build noui

package main

import "io/fs"

// page is none: this build is for tests of the calls and for the generator.
func page() fs.FS { return nil }
