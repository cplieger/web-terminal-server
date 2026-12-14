package main

import (
	"maps"
	"testing"

	"github.com/cplieger/go/errcode"
	"github.com/cplieger/go/httpserver/v3/httpservertest"
	"github.com/cplieger/go/httpwire"
	"github.com/cplieger/web-terminal-engine/v6/terminal"
)

// The package writes exactly codeSpecs (the throttles pass their codes to
// httpserver options, which CheckCodeSpecs does not count), and every code its
// layers answer reaches the client with a remediation.
func TestCodeSpecs_matchSource(t *testing.T) {
	written := maps.Clone(codeSpecs)
	httpservertest.CheckCodeSpecs(t, ".", written)
	for _, code := range []errcode.Code{"non_canonical_path", "unauthorized", "host_not_allowed", "rate_limited", "too_many_auth_failures", "cross_origin_refused", "method_not_allowed", "internal_error"} {
		if spec, ok := catalog.Lookup(code); !ok || spec.Remediation == "" {
			t.Errorf("catalog has no remediation for %q", code)
		}
	}
}

// The catalog holds every code the engine's session routes answer, at the
// engine's status, so the manager's refusals carry a remediation.
func TestCatalogOwnsEngineCodes(t *testing.T) {
	for code, want := range terminal.CodeSpecs() {
		if spec, ok := catalog.Lookup(code); !ok || spec.Status != want.Status || spec.Remediation == "" {
			t.Errorf("catalog %q = %+v (found %v), want status %d with a remediation", code, spec, ok, want.Status)
		}
	}
}

// The two httpserver codes this app rewords carry its words, so an entry keyed
// by the wrong constant, or a dropped one, cannot leave the built-in words in place.
func TestCatalogRewordsServerCodes(t *testing.T) {
	base, err := httpwire.NewCatalog()
	if err != nil {
		t.Fatalf("NewCatalog() error: %v", err)
	}
	for _, code := range []errcode.Code{"cross_origin_refused", "rate_limited"} {
		t.Run(string(code), func(t *testing.T) {
			got, _ := catalog.Lookup(code)
			builtin, _ := base.Lookup(code)
			if got.Remediation == builtin.Remediation {
				t.Errorf("catalog %q remediation = %q, the built-in words, want this app's", code, got.Remediation)
			}
		})
	}
}

// host_not_allowed carries the sentence httpserver's requests-and-responses.md
// gives HostRefusalSpecs("ALLOWED_HOSTS"), so a refusal names the setting.
func TestCatalogHostRefusalNamesTheSetting(t *testing.T) {
	const want = "Add this request's host name to ALLOWED_HOSTS, or use a host name it lists."
	if got, ok := catalog.Lookup("host_not_allowed"); !ok || got.Remediation != want {
		t.Errorf("catalog host_not_allowed = %+v (found %v), want remediation %q", got, ok, want)
	}
}
