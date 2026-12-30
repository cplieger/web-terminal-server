package main

import (
	"bytes"
	"context"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/cplieger/go/core/slogx/capture"
	"github.com/cplieger/go/health/v2"
)

func listenOn(t *testing.T, addr string) net.Listener {
	t.Helper()
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		t.Skipf("%s is not usable here: %v", addr, err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	return ln
}

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var logs bytes.Buffer
	capture.SwapDefault(t, slog.New(slog.NewTextHandler(&logs, nil)))
	return &logs
}

func portOf(t *testing.T, ln net.Listener) string {
	t.Helper()
	return strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
}

// The healthcheck passes at an address that ALLOWED_HOSTS leaves out, because it asks on
// the container's own loopback.
func TestServeLoopback_answersBesideAnAddressOfItsOwn(t *testing.T) {
	ln := listenOn(t, "127.0.0.2:0") // stands for an outside address: 127.0.0.1 does not answer for it
	var ready health.Status
	ready.Set(true)
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	serveLoopback(ctx, ln, &http.Server{Handler: newTestHandler(t, config{hostPolicy: hostPolicyFor(t, "term.example.com")}, &ready, nil), ReadHeaderTimeout: time.Second})

	var out bytes.Buffer
	if got := healthCommand(&out, net.JoinHostPort("192.0.2.5", portOf(t, ln))); got != 0 {
		t.Fatalf("healthCommand = %d (output %q), want 0", got, out.String())
	}
	stop()
	addr := net.JoinHostPort(ownLoopback, portOf(t, ln))
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		again, err := net.Listen("tcp", addr)
		if err == nil {
			_ = again.Close()
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the port is still held after the end: %v", err)
		}
	}
}

func TestServeLoopback_leavesABindThatAnswersThereAlone(t *testing.T) {
	for _, addr := range []string{":0", "127.0.0.1:0"} {
		// A second listener on the port would fail and warn.
		logs := captureLogs(t)
		serveLoopback(t.Context(), listenOn(t, addr), &http.Server{ReadHeaderTimeout: time.Second})
		if logs.Len() != 0 {
			t.Errorf("bound to %q, the log says %q, want nothing", addr, logs.String())
		}
	}
}

func TestServeLoopback_warnsWhenThePortIsTaken(t *testing.T) {
	taken := listenOn(t, "127.0.0.1:0")
	ln := listenOn(t, "127.0.0.2:"+portOf(t, taken))
	logs := captureLogs(t)
	serveLoopback(t.Context(), ln, &http.Server{ReadHeaderTimeout: time.Second})
	if !bytes.Contains(logs.Bytes(), []byte("LISTEN_ADDR")) || bytes.Contains(logs.Bytes(), []byte(portOf(t, taken))) {
		t.Errorf("the log says %q, want LISTEN_ADDR named and no port", logs.String())
	}
}

func TestProbeAddr(t *testing.T) {
	for addr, want := range map[string]string{
		":9000":             ":9000",
		"0.0.0.0:9000":      "127.0.0.1:9000",
		"127.0.0.2:9000":    "127.0.0.2:9000",
		"localhost:9000":    "localhost:9000",
		"192.0.2.5:9000":    "127.0.0.1:9000",
		"[2001:db8::5]:900": "127.0.0.1:900",
		"box.example:9000":  "127.0.0.1:9000",
		"no-port":           "no-port",
	} {
		if got := probeAddr(addr); got != want {
			t.Errorf("probeAddr(%q) = %q, want %q", addr, got, want)
		}
	}
}
