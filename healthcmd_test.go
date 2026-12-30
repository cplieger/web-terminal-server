package main

import (
	"bytes"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cplieger/go/core/masked"
	"github.com/cplieger/go/health/v2"
)

// serveOnLoopback serves h on 127.0.0.1 and returns the ":port" listen address
// the health command is given, as with the image's LISTEN_ADDR=:7681.
func serveOnLoopback(t *testing.T, h http.Handler) string {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	_, port, err := net.SplitHostPort(srv.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	return ":" + port
}

// TestHealthCommand_readsTheServedVerdict runs the health command against the
// app's own handler chain, with ALLOWED_HOSTS naming only an outside name and a
// password set: the probe's loopback request must still be admitted, and the
// exit code must follow the /healthz verdict.
func TestHealthCommand_readsTheServedVerdict(t *testing.T) {
	for _, tc := range []struct {
		name    string
		serving bool
		want    int
		line    string
	}{
		{"serving", true, 0, ""},
		{"starting or draining", false, 1, "unhealthy: LISTEN_ADDR: answered 503 Service Unavailable\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ready health.Status
			ready.Set(tc.serving)
			cfg := config{hostPolicy: hostPolicyFor(t, "term.example.com"), username: "admin", password: masked.NewSecret("pw")}
			addr := serveOnLoopback(t, newTestHandler(t, cfg, &ready, nil))

			var out bytes.Buffer
			if got := healthCommand(&out, addr); got != tc.want {
				t.Fatalf("healthCommand(%q) = %d, want %d (output %q)", addr, got, tc.want, out.String())
			}
			if out.String() != tc.line {
				t.Errorf("output = %q, want %q", out.String(), tc.line)
			}
		})
	}
}

const (
	healthHost = "hunter2-cred-7f3a91.invalid"
	healthPort = "47123"
)

// TestHealthCommand_childStderrOmitsTheAddress runs the image's health command
// through main and pins its whole stderr, so a second channel such as a log
// line cannot print the address beside the diagnostic.
func TestHealthCommand_childStderrOmitsTheAddress(t *testing.T) {
	setServerEnv(t, map[string]string{"LISTEN_ADDR": net.JoinHostPort(healthHost, healthPort)})

	stderr, _, code := runMainChild(t, childRun{args: []string{"health"}, plain: true})

	if code != 1 {
		t.Errorf("exit status = %d, want 1 (stderr %q)", code, stderr)
	}
	prefix := "unhealthy: LISTEN_ADDR: "
	reason, ok := strings.CutPrefix(stderr, prefix)
	if !ok || strings.Count(stderr, "\n") != 1 || strings.TrimSpace(reason) == "" {
		t.Errorf("stderr = %q, want one %q line with a reason", stderr, prefix)
	}
	for _, part := range []string{healthHost, healthPort} {
		if strings.Contains(stderr, part) {
			t.Errorf("stderr = %q carries %q", stderr, part)
		}
	}
}

// TestListenAddr_default pins that the health command and the server read the
// same address, so an unset LISTEN_ADDR is probed where the server binds.
func TestListenAddr_default(t *testing.T) {
	setServerEnv(t, nil)
	if got := listenAddr(); got != defaultAddr {
		t.Errorf("listenAddr() = %q, want %q", got, defaultAddr)
	}
	t.Setenv("LISTEN_ADDR", ":7000")
	if got := listenAddr(); got != ":7000" {
		t.Errorf("listenAddr() = %q, want :7000", got)
	}
	cfg, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.addr != listenAddr() {
		t.Errorf("loadConfig().addr = %q, want listenAddr() = %q", cfg.addr, listenAddr())
	}
}

// TestHealthCommand_probesTheNamedAddress serves on 127.0.0.2, which nothing
// listens on at 127.0.0.1, so a command that ignored the host part of
// LISTEN_ADDR would fail.
func TestHealthCommand_probesTheNamedAddress(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.2:0")
	if err != nil {
		t.Skipf("127.0.0.2 is not usable here: %v", err)
	}
	var ready health.Status
	ready.Set(true)
	srv := httptest.NewUnstartedServer(newTestHandler(t, config{hostPolicy: hostPolicyFor(t, "term.example.com")}, &ready, nil))
	_ = srv.Listener.Close()
	srv.Listener = ln
	srv.Start()
	t.Cleanup(srv.Close)

	addr := ln.Addr().String()
	var out bytes.Buffer
	if got := healthCommand(&out, addr); got != 0 {
		t.Fatalf("healthCommand(%q) = %d, want 0 (output %q)", addr, got, out.String())
	}
}

// The healthcheck asks at the address LISTEN_ADDR names, so /healthz answers there without
// an entry in ALLOWED_HOSTS. Nothing else does, and no other host gets the verdict.
func TestHostGate_letsTheHealthcheckInAtItsOwnAddress(t *testing.T) {
	for name, tc := range map[string]struct {
		listen, url string
		want        int
	}{
		"the healthcheck":                {"192.0.2.5:7681", "http://192.0.2.5:7681" + healthzPath, http.StatusOK},
		"over IPv6":                      {"[2001:db8::5]:7681", "http://[2001:db8::5]:7681" + healthzPath, http.StatusOK},
		"by the name it is bound to":     {"box.example:7681", "http://box.example:7681" + healthzPath, http.StatusOK},
		"the page at that address":       {"192.0.2.5:7681", "http://192.0.2.5:7681/", http.StatusForbidden},
		"the tabs at that address":       {"192.0.2.5:7681", "http://192.0.2.5:7681/api/sessions", http.StatusForbidden},
		"another host":                   {"192.0.2.5:7681", "http://attacker.example" + healthzPath, http.StatusForbidden},
		"another host at every address":  {":7681", "http://attacker.example" + healthzPath, http.StatusForbidden},
		"no list for a bind on them all": {"0.0.0.0:7681", "http://192.0.2.5:7681" + healthzPath, http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			var ready health.Status
			ready.Set(true)
			h := newTestHandler(t, config{addr: tc.listen, hostPolicy: hostPolicyFor(t, "term.example.com")}, &ready, nil)
			req := httptest.NewRequest(http.MethodGet, tc.url, http.NoBody)
			req.RemoteAddr = "192.0.2.5:54321"
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Errorf("GET %s = %d, want %d", tc.url, rec.Code, tc.want)
			}
		})
	}
}
