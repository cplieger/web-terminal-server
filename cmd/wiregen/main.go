// Command wiregen writes the OpenAPI document, its reference pages and the page's client from
// the table of the app's calls. Run it from the root of the module, with -tags noui.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/cplieger/go/wiregen/v3"
	"github.com/cplieger/web-terminal-engine/terminalapp"
	"github.com/cplieger/web-terminal-engine/terminalapp/wirespec"
	"github.com/cplieger/web-terminal-server/internal/app"
)

func main() {
	if err := write(context.Background(), "."); err != nil {
		fmt.Fprintln(os.Stderr, "wiregen:", err)
		os.Exit(1)
	}
}

// write writes them all below root.
func write(ctx context.Context, root string) error {
	r, err := wirespec.Registry[terminalapp.ConditionCode](ctx, app.New("", nil).Config, wirespec.Own{
		Description: "The API of Web Terminal: everything a person can do has a call, and a program does the same with an API key.",
		Rows: func(*terminalapp.App) *terminalapp.Rows {
			rows := app.Rows()
			return &rows
		},
	})
	if err != nil {
		return err
	}
	return r.Generate(ctx, wiregen.WithOpenAPIFiles(filepath.Join(root, "docs", "openapi.json")),
		wiregen.WithReferenceFiles(filepath.Join(root, "docs", "api-reference.html"), filepath.Join(root, "docs", "api-reference.md")),
		wiregen.WithTSDir(filepath.Join(root, "web", "api")))
}
