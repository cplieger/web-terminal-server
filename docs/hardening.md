# Security

This page is for readers who expose web-terminal-server beyond the Docker host, or who want to know what it protects and what the image contains.

## What a login gives

Anyone who can reach the server and pass its login gets an interactive process running `SESSION_CMD`, with the server's privileges. Treat it like exposing SSH.

- A binary built from source listens on `127.0.0.1` by default, so only the same host reaches it until `LISTEN_ADDR` changes.
- The image listens on `:7681`, every interface inside the container, because a published port or a reverse proxy has to reach it. With no `AUTH_PASSWORD` it is therefore open to whoever reaches the published port.
- The server logs a warning at startup when it listens on an address other than loopback without `AUTH_PASSWORD`.

Before you open it beyond a trusted host, do at least one of these:

- Set `AUTH_PASSWORD`. Every route but `/healthz` then asks for HTTP Basic auth. The terminal connection also accepts [a cookie](configuration.md#login) that the browser gets after the login. Choose a long random password. The server [limits wrong logins](configuration.md#login) for each address.
- Put a reverse proxy with its own login in front, such as Caddy with forward auth, oauth2-proxy or Authentik.
- Keep the published port on loopback or a private network.

The built-in login suits a simple setup. A reverse proxy that knows your users is the better choice for anything reachable from the internet.

## Behind a reverse proxy

[Running an app behind a reverse proxy](https://github.com/cplieger/docs/blob/main/docs/reverse-proxy.md) sets web-terminal-server up behind Caddy, nginx, Traefik or Nginx Proxy Manager, with the WebSocket, `ALLOWED_HOSTS` and `TRUSTED_PROXIES` settings it needs.

- Point the proxy at `http://127.0.0.1:7681` when it runs on the Docker host. That the example publishes the port on `127.0.0.1` keeps other machines away from Docker 28 on. Before, [those on the same network could reach such a port](https://docs.docker.com/engine/network/port-publishing/). When it runs in a container on the same Docker network, remove the `ports:` lines and point it at `http://web-terminal-server:7681`.
- Serve the page over HTTPS. Basic auth sends the password with every request.
- Set `TRUSTED_PROXIES` to the proxy's address or its network, so that a stranger's wrong logins count for the stranger's address and not for everybody's. [Login](configuration.md#login) says which one to give.
- For Safari and most iPhone and iPad browsers, do not let the proxy ask with Basic auth. These browsers are built on WebKit, which does not send a Basic auth password with a WebSocket ([WebKit bug 80362](https://bugs.webkit.org/show_bug.cgi?id=80362)). The page then opens, but no terminal connects. Single sign-on works, such as Authentik or oauth2-proxy. The server's own `AUTH_PASSWORD` works too, because it gives the browser [a cookie for the terminal](configuration.md#login).
- Drop or redact the query string of `/ws` in the proxy's own access log, as the next section explains.

## Terminal ids

A terminal connects at `/ws?session=<id>`. With `AUTH_PASSWORD` set, anyone who has logged in and holds that id can join that terminal. Without `AUTH_PASSWORD`, the id alone is enough. The server keeps the id out of its own logs. The access log records the route pattern for terminal paths, and the attach record shortens the id. If your reverse proxy logs query strings, drop or redact the `session` value of `/ws` there.

## DNS rebinding

DNS rebinding reaches even a terminal bound to loopback, through your own browser. A malicious page makes its own host name resolve to this server, and the browser's same-origin checks then pass because the page's origin and the `Host` header agree.

The server refuses every `Host` that `ALLOWED_HOSTS` leaves out, and with the list unset it refuses every one. The one exception is a request the container sends to itself over loopback, naming a loopback host, such as the image's health check. `AUTH_PASSWORD` also stops it, because the attacker's page cannot present your credentials.

## Lines stored in the browser

With `PERSIST_SCROLLBACK` on, its default, the browser keeps up to 200 lines of each terminal's output in this site's `localStorage`, and about 1 MB in total across all terminals. That storage is readable from that browser without reaching the server and without the password, and it outlives the tab. An entry is deleted when you close its terminal, and otherwise after seven days. What ends up there depends on what `SESSION_CMD` prints.

Most ways to read that storage also hand over a live shell, so it is rarely the weakest point. The exception is a time when the stored lines are readable and the shell is not, such as a laptop off the VPN, a stopped container or an expired login. Set `PERSIST_SCROLLBACK=false` on a shared or borrowed device, or where storing command output on disk is not acceptable. With it off, the page also deletes the lines a browser stored while it was on, the next time that browser loads the page.

The stored text never leaves the browser. When it reconnects, the browser tells the server only the number of the last line it kept, and the server sends the lines after it. `localStorage` needs no permission prompt. A browser that blocks site data restores nothing and loads the history from the server as before.

The text size that somebody chooses in the page's settings is kept in the same storage, as a number.

## Limiting what a terminal can do

The terminals run as the container user, which is root by default. Restrict them as your threat model requires:

- Point `SESSION_CMD` at a command that switches to a user other than root. That switch needs the `SETUID` and `SETGID` capabilities, so it does not work with the hardened settings below, which keep no capability.
- Mount only the folders the terminals need, and point `WORK_DIR` at them.

## Hardened compose settings

web-terminal-server runs with `read_only`, `cap_drop: [ALL]` and `no-new-privileges` from [Hardening a compose file](https://github.com/cplieger/docs/blob/main/docs/hardening.md), and needs no capability added back. The terminals still run as root, the image's own user, but with no capabilities. Add these lines to the service in `compose.yaml`:

```yaml
    read_only: true
    cap_drop: [ALL]
    security_opt:
      - "no-new-privileges:true"
    tmpfs:
      - /tmp:rw,noexec,nosuid,nodev,size=16m,mode=1777
      - /root:rw,nosuid,nodev,size=64m,mode=0700  # the shell's home
    user: "0:0"  # root, the user the image already runs as
```

The server keeps no state on disk. The two `tmpfs` folders are for the terminals: `/tmp` for the programs they run, and `/root` as the shell's home. If one of them is missing, the server still starts and opens terminals, and a write from a terminal to that folder fails with `Read-only file system`. Health needs no folder, because the server keeps its verdict in memory and `/healthz` serves it from there.

The `/root` folder hides the image's `.bashrc` and `.profile`, so the shell starts without them. Keep your work in a mounted folder such as `/work`.

## What the image contains

| Component | Source |
| --- | --- |
| Debian, slim variant | The base image, pinned by digest. `apt-get upgrade` runs at build time, so each release ships the current Debian security updates. |
| [web-terminal-engine](https://github.com/cplieger/web-terminal-engine) | The Go engine that runs each terminal, and its TypeScript browser renderer. |
| [web-terminal-ui](https://github.com/cplieger/web-terminal-ui) | The touch-first browser interface. |
| [@cplieger/ui](https://github.com/cplieger/ui), [@cplieger/reactive](https://github.com/cplieger/reactive) | The page's settings, toasts, screen-reader announcements and split view divider, with the stylesheet, fonts and icons they use, and the link gate that decides which terminal links open. That gate opens only `http:` and `https:` links with no user info, control characters or backslash. |
| [httpserver](https://github.com/cplieger/go/tree/main/httpserver) | The HTTP plumbing: access logging, middleware, security headers, static files and rate limiting. |
| [health](https://github.com/cplieger/go/tree/main/health) | The `/healthz` readiness answer and the `health` command the image's healthcheck runs. |
| [envx](https://github.com/cplieger/go/tree/main/core/envx), [slogx](https://github.com/cplieger/go/tree/main/core/slogx) | Typed environment parsing and the structured-logging setup. |
| Monaspace Neon NF | The terminal's text font, fetched at build time and checked against a recorded digest per face. |
| [Web Terminal Glyphs](https://github.com/cplieger/web-terminal-glyphs) | The overlay font for box drawing, blocks, shades, braille and mosaics, digest-checked. The build fails if its cell size differs from the served CSS. |
| Go toolchain, TypeScript compiler | Used at build time only, both checked against a recorded digest per architecture. |

The base image is pinned by digest, and every archive downloaded at build time is checked against a recorded SHA-256. Debian packages come from Debian's signed repositories and are upgraded at each build. Updates arrive as automated pull requests and ship in a fresh image build.

The runtime image adds bash, curl, CA certificates and [tini](https://github.com/krallin/tini), the container's first process, to Debian. So the terminals start with those tools and whatever you mount.

The image carries the license text of web-terminal-server and of every Go module built into it under `/usr/share/licenses/`. Each font's license file is served beside the font, under `/vendor/fonts/` and `/vendor/cplieger-ui/fonts/`. Each browser library's LICENSE and NOTICE are served beside its code, under `/vendor/cplieger-<library>/`.
