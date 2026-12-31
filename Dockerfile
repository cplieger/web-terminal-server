# check=error=true

# --- The page ---
FROM node:26-trixie-slim@sha256:a74d637856659a6f5bb7e8e815a0c9c0be1901711ae0d0279c1e8a53e8d0c27e AS page
WORKDIR /build
# The lock names each package by its sum. No script of a package runs: this page
# drives a shell.
COPY package.json package-lock.json ./
RUN npm ci --ignore-scripts --no-audit --no-fund
COPY vite.config.js ./
COPY web/ web/
COPY docs/openapi.json docs/
RUN node node_modules/vite/bin/vite.js build

# --- The server, with the page in it ---
FROM golang:1.27.5-trixie@sha256:9e90ede802d84ae4c908cea5ebd9751386bd5c925d94e51c45b38844341e4e50 AS builder
ENV CGO_ENABLED=0 GOTOOLCHAIN=auto
WORKDIR /build
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . ./
COPY --from=page /build/dist/ dist/
COPY --from=page /build/node_modules/@cplieger/web-terminal-engine/wire-compatibility.json /tmp/wire.json

# go.mod and package-lock.json name the engine each on its own. A page and a server
# that cannot talk to each other would refuse every terminal while /healthz is green.
# Built and then run, since `go run` gives 1 for every failure, and 2 says here that
# the check itself is broken.
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go build -o /tmp/wirecheck ./scripts/wirecheck && /tmp/wirecheck -manifest /tmp/wire.json

ARG VERSION=dev
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /web-terminal-server .
RUN --mount=type=cache,target=/go/pkg/mod \
    sh scripts/collect-licenses.sh --name web-terminal-server . && \
    mkdir -p /out/usr/share/licenses/web-terminal-server/page && \
    cp -R dist/licenses/. /out/usr/share/licenses/web-terminal-server/page/ && \
    mkdir /out/data

# --- What runs ---
FROM debian:trixie-slim@sha256:faa19aad47c2bab02ff384beff2e98af8a452d6a089015a639b502e123d48979
SHELL ["/bin/bash", "-o", "pipefail", "-c"]

# PKG_REFRESH busts this layer's cache so that `apt-get upgrade` runs on each release
# build (CI passes today's UTC date); the `echo` consumes it, because BuildKit keys a
# RUN only on the build args it uses.
ARG PKG_REFRESH=static
# Declared again after the ARG: hadolint >= 2.15.0 drops a stage's SHELL dialect at the
# next ARG or ENV and reads the rest of the stage as POSIX sh.
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
# bash is what a terminal runs until somebody sets another command; curl and the
# certificates are for whoever works in it; tini, see ENTRYPOINT.
# hadolint ignore=DL3008
RUN echo "OS package refresh: ${PKG_REFRESH}" \
    && apt-get update && apt-get upgrade -y && apt-get install -y --no-install-recommends \
    bash ca-certificates curl tini \
    && rm -rf /var/lib/apt/lists/* \
    && install -d -m 0700 /run/web-terminal-server

COPY --from=builder /web-terminal-server /usr/local/bin/web-terminal-server
COPY --from=builder /out/usr/share/licenses /usr/share/licenses
# Empty, so that the server can tell a folder that was mounted from one that was forgotten.
COPY --from=builder --chmod=1777 /out/data /data

# HTTPS, the plain port that leads there, and health and metrics.
EXPOSE 7681 7682 7683

HEALTHCHECK --interval=30s --timeout=6s --retries=3 --start-period=15s \
    CMD ["/usr/local/bin/web-terminal-server", "health"]

# tini collects what a terminal leaves behind: a process whose parent ended goes to the
# container's first process, and the server waits only for those it started itself. -s
# lets it do so also behind another init, which `init: true` in compose puts first.
ENTRYPOINT ["/usr/bin/tini", "-s", "--", "/usr/local/bin/web-terminal-server"]
