package main

import (
	"io"
	"time"

	"github.com/cplieger/go/core/envx"
	"github.com/cplieger/go/health/v2/probe"
	"github.com/cplieger/go/httpserver/v3"
)

// healthProbeTimeout stays under the image's HEALTHCHECK --timeout=5s, so a hung
// endpoint fails with a written reason instead of being killed.
const healthProbeTimeout = 4 * time.Second

// listenAddr is the server's bind address, which the health command also probes.
func listenAddr() string {
	return httpserver.ListenAddr(envx.String(envx.K("LISTEN_ADDR")), defaultAddr)
}

// healthCommand is the image's healthcheck: it asks /healthz on the address
// listenAddr binds and returns the exit code, writing each failure to w.
func healthCommand(w io.Writer, addr string) int {
	return probe.CheckSetting(w, healthProbeTimeout, "LISTEN_ADDR", probeAddr(addr), healthzPath)
}
