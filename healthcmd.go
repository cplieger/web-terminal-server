package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/cplieger/go/envx/v2"
	"github.com/cplieger/go/health/v2/probe"
	"github.com/cplieger/go/httpserver/v2"
)

// healthProbeTimeout stays under the image's HEALTHCHECK --timeout=5s, so a hung
// endpoint fails with a written reason instead of being killed.
const healthProbeTimeout = 4 * time.Second

// healthClient sends the probe GET straight to the listener: no proxy, whatever
// HTTP_PROXY says, and a new connection each run.
var healthClient = &http.Client{
	Transport: &http.Transport{DisableKeepAlives: true},
	Timeout:   healthProbeTimeout + time.Second, // the context deadline fires first
}

// listenAddr is the server's bind address, which the health command also probes.
func listenAddr() string {
	return httpserver.ListenAddr(envx.String("LISTEN_ADDR"), defaultAddr)
}

// healthCommand is the image's healthcheck: it asks /healthz on the address
// listenAddr binds and returns the exit code, writing each failure to w. A
// failure names LISTEN_ADDR and a fixed reason, never the address, which a
// miswired variable could fill with a credential (CWE-532); probe.Check would
// print the URL and the *url.Error that repeats it.
func healthCommand(w io.Writer, addr string) int {
	url, err := probe.LocalURL(addr, healthzPath)
	if err != nil {
		_, _ = fmt.Fprintln(w, "unhealthy: LISTEN_ADDR is not a host:port with a port from 1 to 65535")
		return 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), healthProbeTimeout)
	defer cancel()
	if reason := healthGet(ctx, url); reason != "" {
		_, _ = fmt.Fprintf(w, "unhealthy: %s on LISTEN_ADDR: %s\n", healthzPath, reason)
		return 1
	}
	return 0
}

// healthGet returns "" for a 2xx answer, else a reason that carries no part of
// target.
func healthGet(ctx context.Context, target string) string {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return "the address gives no valid request"
	}
	resp, err := healthClient.Do(req)
	if err != nil {
		return healthGetFailure(ctx, err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode > 299 {
		return fmt.Sprintf("answered %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	}
	return ""
}

// healthGetFailure names why the GET failed. Only the probe's own expired
// deadline is "no answer": a resolver's shorter timeout also wraps
// context.DeadlineExceeded, and is a lookup failure.
func healthGetFailure(ctx context.Context, err error) string {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fmt.Sprintf("no answer within %v", healthProbeTimeout)
	}
	if dnsErr, ok := errors.AsType[*net.DNSError](err); ok {
		switch {
		case dnsErr.IsTimeout:
			return "the host lookup timed out"
		case dnsErr.IsTemporary:
			return "the host lookup failed temporarily"
		}
		return "the host does not resolve"
	}
	return errnoOr(err, "the request failed")
}
