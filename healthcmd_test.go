package main

import (
	"bytes"
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/cplieger/go/health/v2"
	"github.com/cplieger/go/masked"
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
	}{
		{"serving", true, 0},
		{"starting or draining", false, 1},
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
			if tc.want != 0 && (!strings.Contains(out.String(), "503") || !strings.Contains(out.String(), "LISTEN_ADDR")) {
				t.Errorf("output = %q, want the failure to name LISTEN_ADDR and the 503", out.String())
			}
		})
	}
}

// TestHealthCommand_badListenAddr pins that an address the probe cannot turn
// into a URL fails the check with a reason, and that the reason never echoes
// the value: a compose interpolation mistake can put a credential on any
// variable.
func TestHealthCommand_badListenAddr(t *testing.T) {
	for _, addr := range []string{"no-port", "host:0", "secret-token:99999"} {
		var out bytes.Buffer
		if got := healthCommand(&out, addr); got != 1 {
			t.Fatalf("healthCommand(%q) = %d, want 1", addr, got)
		}
		if !strings.Contains(out.String(), "LISTEN_ADDR") {
			t.Errorf("output = %q, want it to name LISTEN_ADDR", out.String())
		}
		if strings.Contains(out.String(), addr) {
			t.Errorf("output = %q, want the rejected value left out", out.String())
		}
	}
}

// roundTripFunc is an http.RoundTripper made of one function.
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

const (
	healthHost = "hunter2-cred-7f3a91.invalid"
	healthPort = "47123"
)

// TestHealthCommand_failedRequestOmitsTheAddress pins that a well-formed
// LISTEN_ADDR whose request fails is reported by key and a reason that carries
// no part of the address: the request error quotes the URL, the host and the
// port, and a peer's status phrase is its own text.
func TestHealthCommand_failedRequestOmitsTheAddress(t *testing.T) {
	addr := net.JoinHostPort(healthHost, healthPort)
	dial := func(err error) error { return &net.OpError{Op: "dial", Net: "tcp", Err: err} }
	dnsErr := func(e net.DNSError) error { e.Name = healthHost; return dial(&e) }
	for name, tc := range map[string]struct {
		resp *http.Response
		err  error
		want string
	}{
		"host does not resolve": {err: dnsErr(net.DNSError{Err: "no such host", IsNotFound: true}), want: "the host does not resolve"},
		"lookup timed out": {
			err:  dnsErr(net.DNSError{Err: "i/o timeout", IsTimeout: true, UnwrapErr: context.DeadlineExceeded}),
			want: "the host lookup timed out",
		},
		"lookup failed temporarily": {err: dnsErr(net.DNSError{Err: "server misbehaving", IsTemporary: true}), want: "the host lookup failed temporarily"},
		"nothing listening": {
			err: &net.OpError{
				Op: "dial", Net: "tcp", Addr: &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 47123},
				Err: &os.SyscallError{Syscall: "connect", Err: syscall.ECONNREFUSED},
			},
			want: syscall.ECONNREFUSED.Error(),
		},
		"unknown failure": {err: errors.New(addr), want: "the request failed"},
		"peer's status phrase": {
			resp: &http.Response{StatusCode: http.StatusServiceUnavailable, Status: "503 " + healthHost, Body: http.NoBody},
			want: "answered 503 Service Unavailable",
		},
	} {
		t.Run(name, func(t *testing.T) {
			prev := healthClient
			healthClient = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				return tc.resp, tc.err
			})}
			t.Cleanup(func() { healthClient = prev })

			var out bytes.Buffer
			if got := healthCommand(&out, addr); got != 1 {
				t.Fatalf("healthCommand(%q) = %d, want 1", addr, got)
			}
			if want := "unhealthy: " + healthzPath + " on LISTEN_ADDR: " + tc.want + "\n"; out.String() != want {
				t.Errorf("output = %q, want %q", out.String(), want)
			}
		})
	}
}

// TestHealthGetFailure_noAnswerNeedsTheProbeDeadline pins that only the
// probe's own expired deadline reads as no answer: a resolver's shorter timeout
// wraps the same sentinel while the probe still has time.
func TestHealthGetFailure_noAnswerNeedsTheProbeDeadline(t *testing.T) {
	err := &net.OpError{Op: "dial", Net: "tcp", Err: &net.DNSError{
		Err: "i/o timeout", Name: healthHost, IsTimeout: true, UnwrapErr: context.DeadlineExceeded,
	}}
	expired, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer cancel()
	for name, tc := range map[string]struct {
		ctx  context.Context
		want string
	}{
		"probe deadline live":    {ctx: t.Context(), want: "the host lookup timed out"},
		"probe deadline expired": {ctx: expired, want: "no answer within " + healthProbeTimeout.String()},
	} {
		t.Run(name, func(t *testing.T) {
			if got := healthGetFailure(tc.ctx, err); got != tc.want {
				t.Errorf("healthGetFailure() = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestHealthCommand_childStderrOmitsTheAddress runs the image's health command
// through main and pins its whole stderr, so a second channel such as a log
// line cannot print the address beside the diagnostic.
func TestHealthCommand_childStderrOmitsTheAddress(t *testing.T) {
	setServerEnv(t, map[string]string{"LISTEN_ADDR": net.JoinHostPort(healthHost, healthPort)})

	stderr, _, code := runMainChild(t, childRun{args: []string{"health"}, plain: true})

	if code != 1 {
		t.Errorf("exit status = %d, want 1 (stderr %q)", code, stderr)
	}
	prefix := "unhealthy: " + healthzPath + " on LISTEN_ADDR: "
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

// TestHealthProbe_singleAddressBindAdmitted pins the host gate for a bind on
// one non-loopback address that ALLOWED_HOSTS does not list: a request whose
// peer and Host are both the bound address is admitted, and another peer naming
// that Host is refused.
func TestHealthProbe_singleAddressBindAdmitted(t *testing.T) {
	var ready health.Status
	ready.Set(true)
	h := newTestHandler(t, config{hostPolicy: hostPolicyFor(t, "term.example.com")}, &ready, nil)

	local := &net.TCPAddr{IP: net.ParseIP("192.0.2.5"), Port: 7681}
	for _, tc := range []struct {
		name, remoteAddr string
		want             int
	}{
		{"probe from the bound address", "192.0.2.5:54321", http.StatusOK},
		{"another peer naming the bound address", "192.0.2.9:54321", http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "http://192.0.2.5:7681"+healthzPath, http.NoBody)
			req = req.WithContext(context.WithValue(req.Context(), http.LocalAddrContextKey, local))
			req.RemoteAddr = tc.remoteAddr
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Errorf("GET %s from %s = %d, want %d", healthzPath, tc.remoteAddr, rec.Code, tc.want)
			}
		})
	}
}
