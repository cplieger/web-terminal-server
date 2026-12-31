//go:build !noui

package main

import (
	"embed"
	"io/fs"
)

// dist is the built page, which Vite writes (CONTRIBUTING.md).
//
//go:embed all:dist
var dist embed.FS

func page() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // the name is a constant
	}
	return sub
}
