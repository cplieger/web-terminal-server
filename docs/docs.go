// Package docs holds the description of the API, which cmd/wiregen writes from its table.
package docs

import _ "embed"

var (
	// OpenAPI is the description for people and programs.
	//
	//go:embed openapi.json
	OpenAPI []byte
	// Reference is its page for people.
	//
	//go:embed api-reference.html
	Reference []byte
)
