package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"strconv"

	"github.com/cplieger/go/httpserver/v3"
)

const ownLoopback = "127.0.0.1"

// serveLoopback also serves srv on 127.0.0.1 when ln is bound to another single
// address: the healthcheck asks there.
// A port that another program holds there costs only the healthcheck, so it is a warning.
// It ends with ctx.
func serveLoopback(ctx context.Context, ln net.Listener, srv *http.Server) {
	bound, ok := ln.Addr().(*net.TCPAddr)
	if !ok || bound.IP.IsUnspecified() || bound.IP.Equal(net.ParseIP(ownLoopback)) {
		return
	}
	addr := net.JoinHostPort(ownLoopback, strconv.Itoa(bound.Port))
	local, err := httpserver.Listen(ctx, httpserver.ListenSetting{Name: "LISTEN_ADDR", Addr: addr})
	if err != nil {
		slog.Warn("cannot listen on this container's own loopback beside LISTEN_ADDR; the healthcheck cannot reach the server",
			"error", err, "hint", "free the port of LISTEN_ADDR on 127.0.0.1, or name another port")
		return
	}
	go func() {
		if err := httpserver.Run(ctx, srv, local); err != nil {
			slog.Warn("the listener on this container's own loopback ended", "error", err)
		}
	}()
}

// probeAddr is where the health command asks: at addr, or on the container's own
// loopback when addr names an outside address, whose Host ALLOWED_HOSTS may leave out.
func probeAddr(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil || host == "" || httpserver.ClassifyBindHost(host) == httpserver.BindLoopback {
		return addr
	}
	return net.JoinHostPort(ownLoopback, port)
}
