package main

import (
	"maps"
	"net/http"
	"time"

	"github.com/cplieger/go/errcode"
	"github.com/cplieger/go/httpserver/v3"
	"github.com/cplieger/go/httpwire"
	"github.com/cplieger/web-terminal-engine/v6/terminal"
)

// codeSpecs are the codes this app writes itself;
// httpservertest.CheckCodeSpecs holds them to the source.
var codeSpecs = map[errcode.Code]errcode.Spec{
	"unauthorized":           {Status: http.StatusUnauthorized, Remediation: "Send the Basic credentials set in AUTH_USERNAME and AUTH_PASSWORD.", NoEffect: true},
	"too_many_auth_failures": {Status: http.StatusTooManyRequests, Remediation: "Wait for the Retry-After delay, then log in with the right user name and password.", NoEffect: true},
}

// catalog is every code the listener answers, the engine's session routes
// included, with its status and remediation. host_not_allowed takes the
// sentence the ALLOWED_HOSTS policy words, and the entries for two more of
// httpserver's codes restate the built-in status and flags NewCatalog holds
// them to, with this app's words. Its codes are program data, so a refusal is
// a bug in this file and stops the process at start.
var catalog = func() *httpwire.Catalog {
	app := httpwire.PlainSpecs(codeSpecs)
	maps.Copy(app, httpwire.PlainSpecs(httpserver.HostRefusalSpecs("ALLOWED_HOSTS")))
	app[httpwire.CodeCrossOriginRefused] = httpwire.Spec{Status: http.StatusForbidden, Remediation: "Send the request from the terminal page itself, opened at a host name or IP that ALLOWED_HOSTS lists, localhost included. A script sends the header Sec-Fetch-Site: same-origin.", NoEffect: true, PreLookup: true}
	app[httpwire.CodeRateLimited] = httpwire.Spec{Status: http.StatusTooManyRequests, Remediation: "Wait for the Retry-After delay, then open the terminal again.", NoEffect: true, PreLookup: true}
	c, err := httpwire.NewCatalog(sessionSpecs(), app)
	if err != nil {
		panic(err)
	}
	return c
}()

// sessionSpecs is the session routes' code set. The engine states the wait of its 429
// with each answer and cannot name one in the set, where a catalog asks for it.
func sessionSpecs() map[errcode.Code]httpwire.Spec {
	out := httpwire.PlainSpecs(terminal.CodeSpecs())
	limited := out["session_rate_limited"]
	limited.RetryAfter = time.Second
	out["session_rate_limited"] = limited
	return out
}

// errorResponder answers through catalog alone: the listener serves no
// httpwire API, so its refusals carry no Wire-Version.
var errorResponder = httpwire.ListenerResponder(catalog)
