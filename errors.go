package main

import (
	"net/http"

	"github.com/cplieger/go/errcode"
	"github.com/cplieger/go/httpserver/v3"
	"github.com/cplieger/go/httpwire"
	"github.com/cplieger/web-terminal-engine/v6/terminal"
)

// codeSpecs are the codes this app answers that no library lists;
// httpservertest.CheckCodeSpecs holds them to the source.
var codeSpecs = map[errcode.Code]errcode.Spec{
	"non_canonical_path": {Status: http.StatusBadRequest, Remediation: "Send the route path exactly as documented, without empty, dot or dot-dot segments.", NoEffect: true},
	"unauthorized":       {Status: http.StatusUnauthorized, Remediation: "Send the Basic credentials set in AUTH_USERNAME and AUTH_PASSWORD.", NoEffect: true},
}

// catalog is every code the listener answers, the engine's session routes
// included, with its status and remediation. The entries for three of
// httpserver's codes restate the built-in status and flags NewCatalog holds
// them to, with this app's words. Its codes are program data, so a refusal is
// a bug in this file and stops the process at start.
var catalog = func() *httpwire.Catalog {
	app := httpwire.PlainSpecs(codeSpecs)
	app["host_not_allowed"] = httpwire.Spec{Status: http.StatusForbidden, Remediation: "Add the host name you browse to to ALLOWED_HOSTS, or browse to one it lists."}
	app["cross_origin_refused"] = httpwire.Spec{Status: http.StatusForbidden, Remediation: "Send the request from the terminal page itself, opened at a host name or IP that ALLOWED_HOSTS lists, localhost included. A script sends the header Sec-Fetch-Site: same-origin.", NoEffect: true, PreLookup: true}
	app["rate_limited"] = httpwire.Spec{Status: http.StatusTooManyRequests, Remediation: "Wait for the Retry-After delay, then open the terminal again.", NoEffect: true, PreLookup: true}
	c, err := httpwire.NewCatalog(httpwire.PlainSpecs(terminal.CodeSpecs()), app)
	if err != nil {
		panic(err)
	}
	return c
}()

// errorResponder writes every refusal the app's own layers answer, at the
// catalog's status and with its remediation.
var errorResponder = httpserver.ErrorResponder(catalog.Responder())
