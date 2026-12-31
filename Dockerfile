# check=error=true

# --- Builder: Go server + browser bundle (engine + UI compiled with tsc) ---
FROM debian:trixie-slim@sha256:faa19aad47c2bab02ff384beff2e98af8a452d6a089015a639b502e123d48979 AS builder

SHELL ["/bin/bash", "-o", "pipefail", "-c"]
ENV GOTOOLCHAIN=auto

# hadolint ignore=DL3008
RUN apt-get update && apt-get upgrade -y && apt-get install -y --no-install-recommends \
    ca-certificates curl xz-utils && rm -rf /var/lib/apt/lists/*

# Go toolchain for the server binary. Digest-verified per arch: TLS authenticates
# go.dev, not the bytes, and this tarball is the largest single input to the image.
# The digests come from go.dev's own release index, so Renovate's custom datasources
# rewrite the version and both shas as one group.
# renovate: datasource=golang-version depName=golang
ARG GO_VERSION=1.27.5
# renovate: datasource=custom.golang-amd64 depName=golang-amd64
ARG GO_SHA256_AMD64=174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91  # go1.27.5
# renovate: datasource=custom.golang-arm64 depName=golang-arm64
ARG GO_SHA256_ARM64=6646f0fca41f88090aef3ebbfc2b93a80b33c329f16f8a140302809eea0ebbdb  # go1.27.5
RUN ARCH=$(dpkg --print-architecture) && \
    case "$ARCH" in \
      amd64) GO_SHA256="$GO_SHA256_AMD64" ;; \
      arm64) GO_SHA256="$GO_SHA256_ARM64" ;; \
      *) echo "ERROR unsupported-arch: no Go digest pinned for $ARCH" >&2; exit 1 ;; \
    esac && \
    curl --proto '=https' --proto-redir '=https' --tlsv1.2 -fsSL --connect-timeout 20 --max-time 300 --retry 7 --retry-max-time 150 --retry-all-errors --retry-all-errors \
      -o /tmp/go.tar.gz "https://go.dev/dl/go${GO_VERSION}.linux-${ARCH}.tar.gz" && \
    printf '%s  /tmp/go.tar.gz\n' "$GO_SHA256" | sha256sum -c - && \
    tar -C /usr/local -xzf /tmp/go.tar.gz && \
    rm -f /tmp/go.tar.gz
ENV PATH="/usr/local/go/bin:${PATH}"

# tsc, the TypeScript 7 native compiler (a Go binary), compiles the browser TS at
# build time: the `typescript` package's per-platform build. npm publishes only
# SHA-512, so scripts/repin-sha.sh recomputes each sha256 from the marker above
# its ARG. The arch dispatch fails on anything unrecognized rather than
# defaulting to x64.
# renovate: datasource=npm depName=typescript
ARG TS_VERSION=7.1.2
# repin: dep=typescript url=https://registry.npmjs.org/@typescript/typescript-linux-x64/-/typescript-linux-x64-{version}.tgz
ARG TS_SHA256_X64=aebf2043dea481bfe914e5c5243c3cd988ab3b390a412340de0f96583938e866
# repin: dep=typescript url=https://registry.npmjs.org/@typescript/typescript-linux-arm64/-/typescript-linux-arm64-{version}.tgz
ARG TS_SHA256_ARM64=4a04ab4ee5df406b2de7fa09e8c32bdb6992d759cb7d646e176e19bbd8f2d7ea
RUN case "$(dpkg --print-architecture)" in \
      amd64) TS_ARCH=x64; TS_SHA256="$TS_SHA256_X64" ;; \
      arm64) TS_ARCH=arm64; TS_SHA256="$TS_SHA256_ARM64" ;; \
      *) echo "ERROR unsupported-arch: no tsc digest pinned for $(dpkg --print-architecture)" >&2; exit 1 ;; \
    esac && \
    curl --proto '=https' --proto-redir '=https' --tlsv1.2 -fsSL --connect-timeout 20 --max-time 300 --retry 7 --retry-max-time 150 --retry-all-errors --retry-all-errors \
      -o /tmp/tsc.tgz "https://registry.npmjs.org/@typescript/typescript-linux-${TS_ARCH}/-/typescript-linux-${TS_ARCH}-${TS_VERSION}.tgz" && \
    printf '%s  /tmp/tsc.tgz\n' "$TS_SHA256" | sha256sum -c - && \
    tar -xzf /tmp/tsc.tgz -C /tmp && \
    rm -f /tmp/tsc.tgz

WORKDIR /build
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/root/go/pkg/mod go mod download
COPY . ./

# All publish their code as TypeScript source with no built JS. The engine
# and web-terminal-ui go side by side under node_modules/@cplieger so tsc's
# bundler resolution finds the engine when it compiles the UI; ui and reactive go
# outside node_modules, since tsc never emits a module it reaches by import from
# under it, and are linked into it so that the imports of the others resolve.
# These tarballs ARE the served client bundle, so each is downloaded to a
# file (a pipe cannot be hashed before it is consumed) and digest-verified.
# renovate: datasource=npm depName=@cplieger/web-terminal-engine
ARG CPLIEGER_WEB_TERMINAL_ENGINE_VERSION=6.6.0-dev.145
# repin: dep=@cplieger/web-terminal-engine url=https://registry.npmjs.org/@cplieger/web-terminal-engine/-/web-terminal-engine-{version}.tgz
ARG CPLIEGER_WEB_TERMINAL_ENGINE_SHA256=cede022fec6d73cc1874dc85e92b18c45651d7ad14d38a34783a5b534443aa66
# renovate: datasource=npm depName=@cplieger/web-terminal-ui
ARG CPLIEGER_WEB_TERMINAL_UI_VERSION=9.1.0-dev.46
# repin: dep=@cplieger/web-terminal-ui url=https://registry.npmjs.org/@cplieger/web-terminal-ui/-/web-terminal-ui-{version}.tgz
ARG CPLIEGER_WEB_TERMINAL_UI_SHA256=7fb3a1e5f85ce6f501d9bad6e38faeefb76ddc3f0522ff7e7291278f96a5722a
# renovate: datasource=npm depName=@cplieger/ui
ARG CPLIEGER_UI_VERSION=1.3.0-dev.175
# repin: dep=@cplieger/ui url=https://registry.npmjs.org/@cplieger/ui/-/ui-{version}.tgz
ARG CPLIEGER_UI_SHA256=4833cb6309fcd21f405f96782b4d1c45a44a097dd4e463bc6576b19889f7def1
# The forms of ui's settings page run on it.
# renovate: datasource=npm depName=@cplieger/reactive
ARG CPLIEGER_REACTIVE_VERSION=3.0.0-dev.22
# repin: dep=@cplieger/reactive url=https://registry.npmjs.org/@cplieger/reactive/-/reactive-{version}.tgz dest=reactive.tgz
ARG CPLIEGER_REACTIVE_SHA256=78f18c9241389515a4cc712a6ea0e4345d0fc3328012ff538eb2a2bf4f55ae83
RUN mkdir -p node_modules/@cplieger/web-terminal-engine node_modules/@cplieger/web-terminal-ui \
      /tmp/cplieger-ui /tmp/cplieger-reactive && \
    curl --proto '=https' --proto-redir '=https' --tlsv1.2 -fsSL --connect-timeout 20 --max-time 300 --retry 7 --retry-max-time 150 --retry-all-errors --retry-all-errors \
      -o /tmp/reactive.tgz "https://registry.npmjs.org/@cplieger/reactive/-/reactive-${CPLIEGER_REACTIVE_VERSION}.tgz" && \
    curl --proto '=https' --proto-redir '=https' --tlsv1.2 -fsSL --connect-timeout 20 --max-time 300 --retry 7 --retry-max-time 150 --retry-all-errors --retry-all-errors \
      -o /tmp/engine.tgz "https://registry.npmjs.org/@cplieger/web-terminal-engine/-/web-terminal-engine-${CPLIEGER_WEB_TERMINAL_ENGINE_VERSION}.tgz" && \
    curl --proto '=https' --proto-redir '=https' --tlsv1.2 -fsSL --connect-timeout 20 --max-time 300 --retry 7 --retry-max-time 150 --retry-all-errors --retry-all-errors \
      -o /tmp/ui.tgz "https://registry.npmjs.org/@cplieger/web-terminal-ui/-/web-terminal-ui-${CPLIEGER_WEB_TERMINAL_UI_VERSION}.tgz" && \
    curl --proto '=https' --proto-redir '=https' --tlsv1.2 -fsSL --connect-timeout 20 --max-time 300 --retry 7 --retry-max-time 150 --retry-all-errors --retry-all-errors \
      -o /tmp/cplieger-ui.tgz "https://registry.npmjs.org/@cplieger/ui/-/ui-${CPLIEGER_UI_VERSION}.tgz" && \
    printf '%s  /tmp/reactive.tgz\n' "$CPLIEGER_REACTIVE_SHA256" | sha256sum -c - && \
    printf '%s  /tmp/engine.tgz\n' "$CPLIEGER_WEB_TERMINAL_ENGINE_SHA256" | sha256sum -c - && \
    printf '%s  /tmp/ui.tgz\n' "$CPLIEGER_WEB_TERMINAL_UI_SHA256" | sha256sum -c - && \
    printf '%s  /tmp/cplieger-ui.tgz\n' "$CPLIEGER_UI_SHA256" | sha256sum -c - && \
    tar -xzf /tmp/reactive.tgz -C /tmp/cplieger-reactive --strip-components=1 && \
    tar -xzf /tmp/engine.tgz -C node_modules/@cplieger/web-terminal-engine --strip-components=1 && \
    tar -xzf /tmp/ui.tgz -C node_modules/@cplieger/web-terminal-ui --strip-components=1 && \
    tar -xzf /tmp/cplieger-ui.tgz -C /tmp/cplieger-ui --strip-components=1 && \
    ln -s /tmp/cplieger-ui node_modules/@cplieger/ui && \
    ln -s /tmp/cplieger-reactive node_modules/@cplieger/reactive && \
    rm -f /tmp/engine.tgz /tmp/ui.tgz /tmp/cplieger-ui.tgz /tmp/reactive.tgz

# SHELL is declared again because hadolint >= 2.15.0 resets its dialect to sh
# after an ARG that follows a SHELL directive, and would then call the bash arrays
# and process substitution below undefined; drop it when upstream fixes that.
SHELL ["/bin/bash", "-o", "pipefail", "-c"]

# Compile the packages to static/vendor/ and bundle the CSS. tsc is
# not a bundler: the committed static/index.html importmap resolves the bare specifiers
# it leaves, and the committed static/app.js is the entry, so no app code compiles here.
# Keep the cplieger-ui compilation roots in sync with the @cplieger/ui targets in
# static/index.html. Each package's LICENSE and NOTICE are served beside its JS;
# ui's system.css names its icons/ and fonts/ by relative URL, so they land beside
# its css/. One RUN for DL3059.
RUN bash scripts/vendor-tsc.sh /tmp/package/lib/tsc engine \
        node_modules/@cplieger/web-terminal-engine/src static/vendor/cplieger-web-terminal-engine && \
    bash scripts/vendor-tsc.sh /tmp/package/lib/tsc ui \
        node_modules/@cplieger/web-terminal-ui/src static/vendor/cplieger-web-terminal-ui && \
    bash scripts/vendor-tsc.sh /tmp/package/lib/tsc cplieger-ui \
        /tmp/cplieger-ui/src static/vendor/cplieger-ui \
        feedback/toast/toast.ts feedback/announce/announce.ts content/link/link.ts \
        layout/splitter/splitter.ts layout/settings/settings.ts && \
    bash scripts/vendor-tsc.sh /tmp/package/lib/tsc reactive \
        /tmp/cplieger-reactive/src static/vendor/cplieger-reactive dom/index.ts && \
    bash scripts/css-bundle.sh node_modules/@cplieger/web-terminal-ui/css static/style.css && \
    for pkg in web-terminal-engine web-terminal-ui reactive; do \
      cp "node_modules/@cplieger/$pkg/LICENSE" "node_modules/@cplieger/$pkg/NOTICE" "static/vendor/cplieger-$pkg/" || exit 1; \
    done && \
    cp -R /tmp/cplieger-ui/LICENSE /tmp/cplieger-ui/NOTICE /tmp/cplieger-ui/css /tmp/cplieger-ui/icons \
      /tmp/cplieger-ui/fonts static/vendor/cplieger-ui/

# The terminal's two web fonts land in static/vendor/fonts/ (the //go:embed tree),
# each asset pinned by sha256: raw files at a git tag are as mutable as release
# assets. Monaspace Neon NF is the text face, with the nerd-font glyphs system
# fonts lack, as WOFF2 from GitHub's Monaspace repo. The overlay's companion
# metrics in cell.json are constants: when this pin moves, re-measure them in
# cplieger/web-terminal-glyphs. The SIL OFL 1.1 requires the licence with every
# copy; each licence file is named for its family.
# renovate: datasource=github-releases depName=githubnext/monaspace
ARG MONASPACE_VERSION=v1.400
# repin: dep=githubnext/monaspace url=https://raw.githubusercontent.com/githubnext/monaspace/{version}/LICENSE dest=MonaspaceNeonNF-LICENSE
ARG MONASPACE_LICENSE_SHA256=0e84e5f7dd6f05e74a00f2fb828ca43e489d954f5509ff0fa439ea18c0d35fe9
# repin: dep=githubnext/monaspace url=https://raw.githubusercontent.com/githubnext/monaspace/{version}/fonts/Web%20Fonts/NerdFonts%20Web%20Fonts/Monaspace%20Neon/MonaspaceNeonNF-Regular.woff2
ARG MONASPACE_REGULAR_SHA256=8063ea45b6997c658035a4d876f996ecfa306c88fd0541d35d533fb1f9400c84
# repin: dep=githubnext/monaspace url=https://raw.githubusercontent.com/githubnext/monaspace/{version}/fonts/Web%20Fonts/NerdFonts%20Web%20Fonts/Monaspace%20Neon/MonaspaceNeonNF-Bold.woff2
ARG MONASPACE_BOLD_SHA256=45f56dceff8e569d61b6e3168fe208432e7bf0bc3e56e41b4d754cc575a063bd
# repin: dep=githubnext/monaspace url=https://raw.githubusercontent.com/githubnext/monaspace/{version}/fonts/Web%20Fonts/NerdFonts%20Web%20Fonts/Monaspace%20Neon/MonaspaceNeonNF-Italic.woff2
ARG MONASPACE_ITALIC_SHA256=3d77eb9a5ec9e32c5ac7ea49c4325e5d6c8e5fefda7317527de905130a88f3cf
# repin: dep=githubnext/monaspace url=https://raw.githubusercontent.com/githubnext/monaspace/{version}/fonts/Web%20Fonts/NerdFonts%20Web%20Fonts/Monaspace%20Neon/MonaspaceNeonNF-BoldItalic.woff2
ARG MONASPACE_BOLDITALIC_SHA256=5dffc9465be18eb63263671f1f3ba266ede49043cb6b3edcd65ea993c909b3aa

# cplieger/web-terminal-glyphs is the tiling-glyph overlay (box drawing, blocks,
# shades, braille, Powerline, mosaics) drawn for Monaspace Neon NF's cell at 14px
# on a 17px row. It carries no letters, digits or space, so 00-tokens.css lists it
# first in --font-mono and the text face keeps its look; its upright outlines
# must never be slanted or thickened. Apache-2.0 section 4 requires LICENSE and
# NOTICE to travel with the font. cell.json, the released cell contract, is
# fetched for the fontcheck gate, not for the browser.
# renovate: datasource=github-releases depName=cplieger/web-terminal-glyphs
ARG WEB_TERMINAL_GLYPHS_VERSION=v1.1.10
# repin: dep=cplieger/web-terminal-glyphs url=https://github.com/cplieger/web-terminal-glyphs/releases/download/{version}/WebTerminalGlyphs.woff2
ARG WEB_TERMINAL_GLYPHS_SHA256=8f4720fa37eed4cdb3ca070d24fbbce85a5266b63c63e754d78a359509aeb94c
# repin: dep=cplieger/web-terminal-glyphs url=https://github.com/cplieger/web-terminal-glyphs/releases/download/{version}/cell.json dest=WebTerminalGlyphs-cell.json
ARG WEB_TERMINAL_GLYPHS_CELL_SHA256=67def948baef97343ab83d6eaeeb0573db598bd63d23982439bc3e1cb8471800
# repin: dep=cplieger/web-terminal-glyphs url=https://github.com/cplieger/web-terminal-glyphs/releases/download/{version}/LICENSE dest=WebTerminalGlyphs-LICENSE
ARG WEB_TERMINAL_GLYPHS_LICENSE_SHA256=c95bae1d1ce0235ecccd3560b772ec1efb97f348a79f0fbe0a634f0c2ccefe2c
# repin: dep=cplieger/web-terminal-glyphs url=https://github.com/cplieger/web-terminal-glyphs/releases/download/{version}/NOTICE dest=WebTerminalGlyphs-NOTICE
ARG WEB_TERMINAL_GLYPHS_NOTICE_SHA256=a5ac4badcc25b16fd3faed99e48caa48113a491cef3dbdd79d650243afefb4cb

# `set -eu` plus a per-iteration `sha256sum -c` is the whole gate: a for-loop's
# exit status is only its LAST iteration's, so verifying after the loop would
# accept every earlier asset unchecked. Each `*)` arm fails the build when an
# asset has no matching sha ARG, so adding one to a list without its pin cannot
# ship unverified bytes.
RUN set -eu; mkdir -p static/vendor/fonts && \
    for face in Regular Bold Italic BoldItalic; do \
      case "$face" in \
        Regular)    face_sha="$MONASPACE_REGULAR_SHA256" ;; \
        Bold)       face_sha="$MONASPACE_BOLD_SHA256" ;; \
        Italic)     face_sha="$MONASPACE_ITALIC_SHA256" ;; \
        BoldItalic) face_sha="$MONASPACE_BOLDITALIC_SHA256" ;; \
        *) echo "ERROR font-sha-missing: no digest pinned for face $face" >&2; exit 1 ;; \
      esac; \
      curl --proto '=https' --proto-redir '=https' --tlsv1.2 -fsSL --connect-timeout 20 --max-time 300 --retry 7 --retry-max-time 150 --retry-all-errors --retry-all-errors \
        -o "static/vendor/fonts/MonaspaceNeonNF-${face}.woff2" \
        "https://raw.githubusercontent.com/githubnext/monaspace/${MONASPACE_VERSION}/fonts/Web%20Fonts/NerdFonts%20Web%20Fonts/Monaspace%20Neon/MonaspaceNeonNF-${face}.woff2"; \
      printf '%s  static/vendor/fonts/MonaspaceNeonNF-%s.woff2\n' "$face_sha" "$face" | sha256sum -c -; \
    done; \
    curl --proto '=https' --proto-redir '=https' --tlsv1.2 -fsSL --connect-timeout 20 --max-time 300 --retry 7 --retry-max-time 150 --retry-all-errors --retry-all-errors \
      -o static/vendor/fonts/MonaspaceNeonNF-LICENSE \
      "https://raw.githubusercontent.com/githubnext/monaspace/${MONASPACE_VERSION}/LICENSE"; \
    printf '%s  static/vendor/fonts/MonaspaceNeonNF-LICENSE\n' "$MONASPACE_LICENSE_SHA256" | sha256sum -c -; \
    for asset in WebTerminalGlyphs.woff2 cell.json LICENSE NOTICE; do \
      case "$asset" in \
        WebTerminalGlyphs.woff2) asset_sha="$WEB_TERMINAL_GLYPHS_SHA256";         dest=WebTerminalGlyphs.woff2 ;; \
        cell.json)               asset_sha="$WEB_TERMINAL_GLYPHS_CELL_SHA256";    dest=WebTerminalGlyphs-cell.json ;; \
        LICENSE)                 asset_sha="$WEB_TERMINAL_GLYPHS_LICENSE_SHA256"; dest=WebTerminalGlyphs-LICENSE ;; \
        NOTICE)                  asset_sha="$WEB_TERMINAL_GLYPHS_NOTICE_SHA256";  dest=WebTerminalGlyphs-NOTICE ;; \
        *) echo "ERROR font-sha-missing: no digest pinned for glyph asset $asset" >&2; exit 1 ;; \
      esac; \
      curl --proto '=https' --proto-redir '=https' --tlsv1.2 -fsSL --connect-timeout 20 --max-time 300 --retry 7 --retry-max-time 150 --retry-all-errors --retry-all-errors \
        -o "static/vendor/fonts/${dest}" \
        "https://github.com/cplieger/web-terminal-glyphs/releases/download/${WEB_TERMINAL_GLYPHS_VERSION}/${asset}"; \
      printf '%s  static/vendor/fonts/%s\n' "$asset_sha" "$dest" | sha256sum -c -; \
    done

# Content-address the fonts the bundle names, so a face whose bytes change under one
# upstream filename reaches a returning reader on the next load rather than when its
# max-age expires. main.go's staticCacheControl grants `immutable` off the NAME, so
# dropping this step degrades to revalidation instead of to a stale face. index.html is
# rewritten too: its font preload gates the first frame, so a stale href there spends a
# round trip on a 404 instead of starting the fetch the hint exists for.
RUN bash scripts/font-fingerprint.sh static/vendor/fonts static/style.css static/index.html && \
    bash scripts/assert-emit.sh /tmp/package/lib/tsc static/index.html static

# Cell-contract gate: the overlay's glyphs are drawn for one cell, and the overlay
# pin and the UI pin move in separate Renovate PRs, so a bump that moves the cell
# must fail here rather than reflow the terminal behind a green build. It runs
# after the fonts and the CSS bundle because it compares the bundle this build
# serves with the assets beside it; `fontcheck -h` states what it checks. Built,
# not `go run`, for the wire-floor gate's reason; the binary stays in tmpfs.
RUN --mount=type=cache,target=/root/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=tmpfs,target=/tmp/fontcheck-bin \
    go build -o /tmp/fontcheck-bin/fontcheck ./scripts/fontcheck && \
    /tmp/fontcheck-bin/fontcheck -cell static/vendor/fonts/WebTerminalGlyphs-cell.json -css static/style.css -fonts static/vendor/fonts

# Wire-floor gate: go.mod's engine module and the npm client pin move
# independently, so their pairing is governed by the engine's wire-compatibility
# floors; a declared-incompatible pair refuses every session at first connect
# (close 4002) while /healthz stays green. The client floors come from the
# vendored package's wire-compatibility.json (read by terminal.ReadWireManifest),
# the server floors from the engine's Go API. Built, then invoked: `go run`
# reports 1 for any non-zero exit, and the gate's 2 means "fix the gate".
RUN --mount=type=cache,target=/root/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=tmpfs,target=/tmp/wirecheck-bin \
    WIRE_MANIFEST=node_modules/@cplieger/web-terminal-engine/wire-compatibility.json && \
    test -f "$WIRE_MANIFEST" || { echo "wire-floor-gate: $WIRE_MANIFEST missing from the vendored engine artifact (fix the gate, do not bump a pin)" >&2; exit 2; } && \
    go build -o /tmp/wirecheck-bin/wirecheck ./scripts/wirecheck && \
    /tmp/wirecheck-bin/wirecheck -manifest "$WIRE_MANIFEST"

# Build the static binary with assets embedded via go:embed. Both caches are mounted:
# the wirecheck step above fills them, and without the mounts here that work is thrown
# away and the shipped binary's compile redoes the whole module graph every build.
RUN --mount=type=cache,target=/root/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /web-terminal-server .

COPY scripts/collect-licenses.sh scripts/
RUN --mount=type=cache,target=/root/go/pkg/mod \
    sh scripts/collect-licenses.sh --name web-terminal-server .

# --- Runtime: minimal Debian with a shell for the default SESSION_CMD ---
FROM debian:trixie-slim@sha256:faa19aad47c2bab02ff384beff2e98af8a452d6a089015a639b502e123d48979

SHELL ["/bin/bash", "-o", "pipefail", "-c"]

# bash for the default command; curl and ca-certificates for HTTPS from the
# shell; tini, see ENTRYPOINT. Operators who set a different SESSION_CMD layer their
# own tools on top.

# PKG_REFRESH busts this layer's cache so `apt-get upgrade` runs on each release
# build (CI passes today's UTC date); the `echo` consumes it, because BuildKit
# keys a RUN only on the build args it uses.
ARG PKG_REFRESH=static
# Re-declared after the ARG above: hadolint >= 2.15.0 drops a stage's SHELL
# dialect at the next ARG/ENV and shellchecks the rest of the stage as POSIX
# sh. Docker-side a no-op (same shell, no layer); it keeps the SC checks live.
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
# hadolint ignore=DL3008
RUN echo "OS package refresh: ${PKG_REFRESH}" \
    && apt-get update && apt-get upgrade -y && apt-get install -y --no-install-recommends \
    bash ca-certificates curl tini \
    && rm -rf /var/lib/apt/lists/*

COPY --from=builder /web-terminal-server /usr/local/bin/web-terminal-server
COPY --from=builder /out/usr/share/licenses /usr/share/licenses

# In a container the server must listen on all interfaces to be reachable via
# the published port or a reverse proxy (the binary's own default is loopback).
# SECURITY: do not publish this port to an untrusted network without auth — set
# AUTH_PASSWORD or front it with an authenticating reverse proxy. See README.
ENV LISTEN_ADDR=:7681
ENV SESSION_CMD=/bin/bash
EXPOSE 7681

HEALTHCHECK --interval=30s --timeout=5s --retries=3 --start-period=15s \
    CMD ["/usr/local/bin/web-terminal-server", "health"]

# tini collects what a session leaves behind: a process whose parent ended goes to the
# container's first process, and the server waits only for those it started itself. -s
# lets it do so also behind another init, which `init: true` in compose puts first.
ENTRYPOINT ["/usr/bin/tini", "-s", "--", "/usr/local/bin/web-terminal-server"]
