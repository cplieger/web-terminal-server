# web-terminal-server

[![Image Size](https://img.shields.io/endpoint?url=https://raw.githubusercontent.com/cplieger/web-terminal-server/badges/size.json)](https://github.com/cplieger/web-terminal-server/pkgs/container/web-terminal-server) [![Platforms](https://img.shields.io/badge/platforms-amd64%20%7C%20arm64-blue)](https://github.com/cplieger/web-terminal-server/pkgs/container/web-terminal-server) [![base: Debian](https://img.shields.io/badge/base-Debian-A81D33?logo=debian)](https://github.com/cplieger/web-terminal-server/blob/main/Dockerfile) [![Mutation](https://img.shields.io/endpoint?url=https://raw.githubusercontent.com/cplieger/web-terminal-server/badges/mutation.json)](https://github.com/cplieger/web-terminal-server/issues?q=label%3Agremlins-tracker) [![SBOM](https://img.shields.io/badge/SBOM-SPDX-1D4ED8)](https://github.com/cplieger/web-terminal-server/releases)

> This README may describe changes that are not released yet. For the newest stable release, follow the [README on the `main` branch](https://github.com/cplieger/web-terminal-server/blob/main/README.md).

<!-- hub-overview BEGIN -->
web-terminal-server puts a shell in your browser, on a phone or a desktop, running in a container on your server. Each tab runs bash or a command you choose, and works on the folders you mount into the container. It is also the most basic app on [web-terminal-engine](https://github.com/cplieger/web-terminal-engine) and [web-terminal-ui](https://github.com/cplieger/web-terminal-ui), so you can see their interface here and start from it for a terminal app of your own.

![web-terminal-server in the browser with five named tabs along the bottom and the split view open. The left pane shows a git log, a directory listing and a passing test run. The right pane shows curl requests, a tail of JSON logs, go vet and git status.](docs/images/header.png)

## What it does

Use a terminal on your server from any browser, and pick it up on any device.

- Gives each tab its own terminal, and a split view shows two at once.
- Works on a phone, with on-screen keys for Tab, Esc, the arrows, Enter and Ctrl.
- Keeps every terminal running when you close the page, and reopens your tabs on any device.
- Names each tab after what runs in it, or a name you type.

## Who it is for

web-terminal-server is built for people who want a shell on their own server from any device, with nothing to install on it. Everyone uses one login and shares the same tabs. Restarting or updating the container ends them.

You need a Docker host, and a private network or a reverse proxy with a login in front of it.

Other tools suit other setups:

- Consider [ttyd](https://github.com/tsl0922/ttyd) if you want a command-line tool that shares a terminal over the web and runs any command you give it, read-only unless you pass `--writable`.
- Consider [WeTTY](https://github.com/butlerx/wetty) if you want a browser login to SSH on any host.
- Consider [Web Terminal for Kiro](https://github.com/cplieger/web-terminal-kiro), by the same author, if you want the Kiro agent in each tab.

web-terminal-server is free software under the MPL-2.0 license.
<!-- hub-overview END -->

## Quick start

The image is on GitHub Container Registry and on Docker Hub as `cplieger/web-terminal-server`, for `amd64` and `arm64`. This is the [`compose.yaml`](compose.yaml) in this repository.

```yaml
services:
  web-terminal-server:
    image: ghcr.io/cplieger/web-terminal-server:latest
    container_name: web-terminal-server
    restart: unless-stopped
    # Required. An init at PID 1 cleans up the processes each terminal leaves behind.
    init: true

    environment:
      # Change this before the first start. Without a password there is no login.
      AUTH_PASSWORD: "your-terminal-password"
      # Every host name or IP you open the terminal at. Any other name is refused.
      ALLOWED_HOSTS: "localhost,term.example.com"
      # The folder each new terminal starts in. It must exist in the container.
      WORK_DIR: "/work"

    ports:
      # Reachable from this host only. Read README "Security" before opening it wider.
      - "127.0.0.1:7681:7681"

    volumes:
      # The container runs as root, so files created here belong to root on the host.
      - "./work:/work"
```

1. Save the file as `compose.yaml`.
2. Replace `your-terminal-password` with a password of your own.
3. Set `ALLOWED_HOSTS` to every host name or IP you will open the terminal at, for example `localhost,192.0.2.10,term.example.com`. The server refuses every host the list leaves out, `localhost` included: a browser on the Docker host reaches the container through the published port, not over the container's own loopback.
4. Run `docker compose up -d` in the same folder. Docker creates the `work` folder next to the file.
5. On the Docker host, open `http://localhost:7681`.
6. Log in as `admin` with your password.

Run `docker logs web-terminal-server`. You should see `web-terminal-server listening`. If the container stops with `web-terminal-server exited with error`, the `error` field of that line names the setting to fix.

The example port answers on the Docker host only. To use the terminal from a phone or another computer, put a [reverse proxy](https://github.com/cplieger/docs/blob/main/docs/reverse-proxy.md) with a login in front of it, as [Security](docs/hardening.md) describes, and add the name you reach the proxy at to `ALLOWED_HOSTS`. On a private network you can instead change the port line to `"7681:7681"`, keep the password, and add the address you browse to, such as `192.0.2.10`, to `ALLOWED_HOSTS`.

## Naming and arranging terminals

Each tab is named after the command running in it, the folder an idle shell sits in, or the title a program sets. To type your own name, double-click the tab, press `F2` on it, or right-click it and choose **Rename**. **Use automatic name** in the same menu removes it again.

The split button at the end of the tab row opens a second pane. To show a tab in one pane, choose **Snap to left** or **Snap to right** in its menu, or drag it onto that half of the screen. Names and the layout are stored on the server, so every device and window shows the same tabs.

## Configuration reference

Each setting is an environment variable in `compose.yaml`. The server reads them once at start, so run `docker compose up -d` again after a change. The defaults below are the image's. Every setting except `ALLOWED_HOSTS` is optional: without it the server refuses every browser.

| Variable | Description | Default |
| --- | --- | --- |
| `AUTH_PASSWORD` | Password for HTTP Basic auth on every page and terminal connection. `/healthz` answers without it. With `AUTH_PASSWORD_FILE` unset, a blank value (empty, or only Unicode white space or default ignorable characters) stops the start. Leave both unset for no login. | _(unset)_ |
| `AUTH_PASSWORD_FILE` | Path to a file holding the password, such as a Docker secret. It takes precedence over `AUTH_PASSWORD` and keeps the password out of `docker inspect`. | _(unset)_ |
| `AUTH_USERNAME` | User name for that login, used only when a password is set through either setting. | `admin` |
| `ALLOWED_HOSTS` | Comma-separated host names and IPs you open the terminal at, `localhost` included. Every other host is refused, reads included. Unset, the server answers only requests over the container's own loopback, such as its healthcheck. | _(unset)_ |
| `WORK_DIR` | The folder each new terminal starts in. It must exist. | _(unset)_ |
| `SESSION_CMD` | The command each terminal runs, split on spaces. Use a script for anything more complex. | `/bin/bash` |
| `IDLE_TIMEOUT` | Close terminals nobody has had open for this long, as a duration such as `30m`. | _(unset)_ |
| `MAX_SESSIONS` | How many terminals can be open at once, so that a script gone wrong does not use up the host's memory. `0` means no limit. | `50` |
| `PERSIST_SCROLLBACK` | Keep each tab's newest 200 lines in the browser, so a reloaded page fills in faster. `false` turns it off. | `true` |
| `SCROLLBACK` | Lines of history kept per terminal on the server. | `100000` |
| `TRUSTED_PROXIES` | The address of your reverse proxy, or its network, such as `172.18.0.0/16`. The server then takes the real client from the proxy's `X-Forwarded-For` header, for the access log and for the limit on wrong logins. Every machine in that network can claim to be any visitor. Leave it empty if you have no proxy. | _(unset)_ |
| `LISTEN_ADDR` | Listen address as `host:port`. The healthcheck asks the same address, or `127.0.0.1` when the host part is empty. If you name one address here, such as `192.0.2.10:7681`, put it into `ALLOWED_HOSTS` too. | `:7681` |
| `LOG_LEVEL` | `debug`, `info`, `warn` or `error`. An unknown value falls back to `info` with a warning. | `info` |

[Configuration](docs/configuration.md) has the details of each setting.

| Mount | Description |
| --- | --- |
| _(any path)_ | Nothing is required. Mount what the terminals should reach and point `WORK_DIR` at it. |

| Port | Description |
| --- | --- |
| `7681` | The web page, the terminal API, the terminal connections and `GET /healthz` for an uptime prober |

## Security

Whoever passes the login gets a shell inside the container, as root by default. Treat the port like SSH. [Limiting what a terminal can do](docs/hardening.md#limiting-what-a-terminal-can-do) shows how to start terminals as another user. The image listens on every interface inside the container, so the published port decides who reaches it.

- Set `AUTH_PASSWORD`, or put a reverse proxy with its own login in front. Wrong logins are limited for each address.
- Set `ALLOWED_HOSTS` to the exact names you open it at. The server refuses every other name, which stops a malicious web page from using your browser to reach a terminal that answers on the Docker host only. This attack is called DNS rebinding.
- Without `AUTH_PASSWORD`, a terminal's id in `/ws?session=<id>` lets anyone join it. Keep that query string out of your proxy's access log.
- The browser keeps each tab's newest 200 lines for up to seven days, readable by anyone using that browser without the password. Set `PERSIST_SCROLLBACK=false` on a shared device.

[Security](docs/hardening.md) covers the reverse proxy, the stored lines, hardening and what the image contains.

## Troubleshooting

An unhealthy container means the server is not answering its health check, or a shutdown has begun. Docker does not restart the container for it, so `docker ps` shows `unhealthy` while the container keeps running. Docker health alerts nobody by itself. To be told when the server is down, set up a probe as [Knowing the app is alive](docs/monitoring.md#knowing-the-app-is-alive) describes.

- `docker ps` shows `unhealthy` while the page works. This happens when `LISTEN_ADDR` names one address or host name that `ALLOWED_HOSTS` leaves out. Add it to `ALLOWED_HOSTS`. Only `localhost` and loopback addresses such as `127.0.0.1` need no entry.
- The log warns that the server runs as PID 1. Add `init: true` to the service, or `--init` to `docker run`.
- The browser shows `host not allowed`. Add that host name to `ALLOWED_HOSTS`.
- The page loads but says `Could not open a terminal`, and the browser's network panel shows `403` with the code `cross_origin_refused`. Open the page at a name or address `ALLOWED_HOSTS` lists, `localhost` included. A script sends `Sec-Fetch-Site: same-origin`.
- The container stops with `web-terminal-server exited with error`. Its `error` field names the problem and its `stage` field names the step that failed.

[How it works](docs/how-it-works.md) lists every startup stage and what the logs record. [Monitoring](docs/monitoring.md) says how to probe the server.

## Monitoring

web-terminal-server serves no metrics and ships no alert rules. The image has a Docker healthcheck, and [Knowing the app is alive](docs/monitoring.md#knowing-the-app-is-alive) says what it proves and who is told.

## Documentation

- [Configuration](docs/configuration.md) explains every setting, the mounts and the ports.
- [Security](docs/hardening.md) covers the reverse proxy, the lines stored in the browser, hardening and what the image contains.
- [How it works](docs/how-it-works.md) covers sessions, startup failures and the logs.
- [Monitoring and alerts](docs/monitoring.md) says how to probe the server and who is told when it is down.

## Credits

The terminal is [web-terminal-engine](https://github.com/cplieger/web-terminal-engine) and [web-terminal-ui](https://github.com/cplieger/web-terminal-ui), both by the same author, and its toasts, screen-reader announcements and the check that decides which terminal links can be opened come from [@cplieger/ui](https://github.com/cplieger/ui), by the same author too. Its text font is [Monaspace](https://github.com/githubnext/monaspace) Neon NF, by GitHub Next.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## Disclaimer

This project is built with care and follows security best practices, but it is intended for personal / self-hosted use. No guarantees of fitness for production environments. Use at your own risk.

This project was built with AI assistance. The human maintainer defines architecture, supervises implementation, and makes all final decisions.

## License

MPL-2.0. See [LICENSE](LICENSE). The image carries its own license text and that of every Go module built into it under `/usr/share/licenses/`. Each browser library and font keeps its licence beside it under `/vendor/`.

The image redistributes web fonts and icons under their own licences, each served beside the files it covers. Monaspace Neon NF is under the SIL Open Font License 1.1 (`/vendor/fonts/MonaspaceNeonNF-LICENSE`). Web Terminal Glyphs, the tiling overlay listed ahead of it, is under Apache-2.0 (`/vendor/fonts/WebTerminalGlyphs-LICENSE`, with its `/vendor/fonts/WebTerminalGlyphs-NOTICE`). The toast stylesheet from @cplieger/ui brings the Atkinson Hyperlegible fonts, under the SIL Open Font License 1.1 (`/vendor/cplieger-ui/fonts/`), and icons drawn from Lucide and Feather, under ISC and MIT (`/vendor/cplieger-ui/icons/LICENSE-lucide`).
