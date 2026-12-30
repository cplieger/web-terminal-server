package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cplieger/go/core/masked"
)

// FuzzBasicAuthRejectsWrongCredentials asserts the auth gate's security
// invariant: only the exact configured (username, password) pair is
// accepted, every other pair gets 401. It drives basicAuthGate.middleware,
// which charges each rejected pair to the limit on wrong passwords.
func FuzzBasicAuthRejectsWrongCredentials(f *testing.F) {
	const user, pass = "admin", "s3cret"
	f.Add("admin", "wrong")
	f.Add("root", "s3cret")
	f.Add("", "")
	f.Add("admin", "")
	f.Add("admin\x00", "s3cret")
	f.Add("admin", "s3cret ")
	f.Fuzz(func(t *testing.T, inUser, inPass string) {
		if inUser == user && inPass == pass {
			return // the one accepted pair; covered by the unit test
		}
		next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.SetBasicAuth(inUser, inPass)
		gate, err := newBasicAuthGate(user, masked.NewSecret(pass), nil)
		if err != nil {
			t.Fatal(err)
		}
		gate.middleware(next).ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("basicAuth accepted non-matching credentials (user=%q, pass=%q): status=%d, want 401",
				inUser, inPass, rec.Code)
		}
	})
}
