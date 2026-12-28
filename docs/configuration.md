# Configuration

This page explains every setting of web-terminal-server, for readers who want to change more than the quick start sets. The README's [Configuration reference](../README.md#configuration-reference) has the short table.

## Where settings live

All configuration is environment variables. The server reads them once at start, so recreate the container after a change. These variables are the whole set.

Where the image and a binary built from source differ, this page says so. The image sets `LISTEN_ADDR=:7681` and `SESSION_CMD=/bin/bash`.

## Login

- `AUTH_PASSWORD` turns on HTTP Basic auth. Every route but `/healthz` then asks for it. The terminal connection at `/ws` also accepts the cookie described below. With `AUTH_PASSWORD_FILE` unset, a blank `AUTH_PASSWORD` stops the start with an error naming `AUTH_PASSWORD`. Blank means empty, such as `AUTH_PASSWORD: ${TERMINAL_PASSWORD}` with `TERMINAL_PASSWORD` unset, or made only of characters Unicode classes as white space or default ignorable, such as spaces, tabs or a byte order mark. With both settings unset there is no login.
- `AUTH_PASSWORD_FILE` names a file holding the password instead, such as a Docker secret, and wins over `AUTH_PASSWORD`. One trailing line ending is removed. A file that cannot be read, or whose content is blank, stops the start with an error naming the setting. So does an `AUTH_PASSWORD_FILE` that is set but empty, such as `AUTH_PASSWORD_FILE: ${PASSWORD_PATH}` with `PASSWORD_PATH` unset, even when `AUTH_PASSWORD` is set. If you use a Docker secret, set `PASSWORD_PATH` to its mounted path inside the container. Remove `AUTH_PASSWORD_FILE` only when you set a nonempty `AUTH_PASSWORD` or mean to turn the built-in login off.
- `AUTH_USERNAME` is the user name for that login. It defaults to `admin` and is used only when a password is set, through either setting.

The terminals do not inherit the password. The server removes `AUTH_PASSWORD` and `AUTH_PASSWORD_FILE` from its environment before it starts the first one, so `env` does not show them. This prevents a leak by accident, for example in a pasted output. It does not stop somebody who already has a shell: running as the same user as the server, a shell can read the password file and the server's start environment in `/proc`. `docker inspect` and `docker exec` still show the variables to whoever may use Docker on the host.

After a right login the browser also gets a cookie for the terminal connection, because Safari and most browsers on iPhones and iPads do not send the password there. The cookie works for `/ws` alone, and only together with the id of a terminal, which the server gives out only after a login. It ends when the browser closes, and the server refuses it after a week. The page gets a new one whenever it asks for its terminals. If a page that was open for longer than a week stays offline, reload it. Browsers do not separate cookies by port, so another web app at the same host name that also uses `/ws` receives it too. It cannot connect without the id of a terminal.

To stop guessing, the server limits wrong logins. Past a limit it refuses the right password too, with `429` and the wait in `Retry-After`:

- 10 wrong logins from one address within 15 minutes block that address. An IPv6 address counts with its whole `/64` network.
- 60 wrong logins from all addresses together within 15 minutes block every address, except one that has logged in during the last 7 days since the server started and has made no mistake in the last 15 minutes.
- A browser that has logged in since the server started has 10 wrong logins of its own before its address counts, so wrong logins from elsewhere do not block it. It gets a cookie for that, which does not log anybody in. A browser does not send this cookie when you follow a link from another site, so type the address or use a bookmark.

Somebody who keeps guessing from many addresses can block every new browser for as long as it goes on. After a restart of the server that includes the browsers that had logged in before. A stranger who can reach the terminal can do this, so put a reverse proxy with its own login in front of it, and keep the terminal's own port private.

Behind a reverse proxy, set `TRUSTED_PROXIES`. Without it all visitors count as one address, the proxy's, and a stranger's wrong logins block every new browser. A proxy in a container has no fixed address, so give the Docker network it shares with the terminal, such as `172.18.0.0/16`. Every machine in that network can then choose the address its wrong logins count for, and only the limit for all addresses together still stops it. When the proxy runs on the Docker host itself, the server sees the gateway address of the container's Docker network, not `127.0.0.1`. Give that address by itself, because a network never covers it. While `TRUSTED_PROXIES` is unset, the access log shows the address the server sees as `client_ip`. The proxy has to add the visitor's address to `X-Forwarded-For`. Caddy and Traefik do. In nginx, set `proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;`. Let only the proxy reach the terminal's port, and check afterwards that the log shows your own address.

## Host names

`ALLOWED_HOSTS` is a comma-separated list of exact host names and IPs this server answers for. A request with any other `Host` header is refused with `403` and the code `host_not_allowed`, whose remediation names `ALLOWED_HOSTS`. This is what stops DNS rebinding, explained in [Security](hardening.md#dns-rebinding).

- Write bare names or IPs, such as `localhost,192.0.2.10,term.example.com`. A scheme, a path, a CIDR or a lone port such as `:7681` is dropped with a warning. A port on a name or IP, such as `localhost:7681`, is ignored, so that host matches on every port.
- A request from a loopback client to a loopback host name is always accepted. That keeps the healthcheck and a `GET` from `curl` on the same host working, while a remote client sending a loopback `Host` is still refused. A write from `curl` or another client that is not a browser must also send `Sec-Fetch-Site: same-origin`, or an `Origin` equal to the URL on a host the list names. A browser at `localhost` or `127.0.0.1` sends that header itself. When `LISTEN_ADDR` names one address that is not loopback, the healthcheck asks that address, so add it to the list. An uptime prober from outside must use a name in the list.
- A malformed entry is dropped, and startup goes on. One warning names each dropped entry's position in the list, counted from 1 with empty entries counted, never its text, and says how many distinct hosts were kept. If every entry is malformed, the server answers only requests over loopback.
- The list is also what lets the page write over plain HTTP. A browser marks a write to an `https` or `localhost` address as coming from the page itself, but not a write to a plain-HTTP LAN address such as `http://192.0.2.10:7681`. The server accepts that write, such as opening, renaming or closing a terminal, only when its `Origin` is the address it was sent to and that host name or IP is in the list. A host the list leaves out is still refused with `host_not_allowed`. A write the host check admitted that sent neither `Sec-Fetch-Site: same-origin` nor that matching `Origin` is refused with `403` and the code `cross_origin_refused`.
- Unset or blank, the server refuses every host, reads included, except the requests from loopback described above, such as the healthcheck. A browser on the Docker host reaches the container through a published port, not over its loopback, so list `localhost` too. The server warns at startup that every host is refused until it is listed, except over loopback.

## What each terminal runs

- `SESSION_CMD` is the command each terminal runs. It defaults to `/bin/bash`. The value is split on spaces and nothing else, so put a command with quotes or pipes in a script and point `SESSION_CMD` at the script. An empty value stops startup.
- `WORK_DIR` is the folder each new terminal starts in. It must be an existing directory the server can enter. A missing folder, one it cannot enter, and a file each stop startup with their own message. Unset, terminals start in the server's own working directory.
- `IDLE_TIMEOUT` closes a terminal that no browser has had open for that long. Write it as a duration such as `30m` or `2h`. Unset or `0` keeps terminals until they exit or the container stops. A negative or unreadable value stops startup.
- `MAX_SESSIONS` is how many terminals can be open at once. It defaults to `50`, so that a page or a script gone wrong does not use up the host's memory. While that many are open, a new one is refused, and nothing starts. A terminal whose program has ended counts until you close it or `IDLE_TIMEOUT` does. `0` means no limit. A negative or unreadable value stops startup.

## Scrollback

- `SCROLLBACK` is how many lines of history the server keeps per terminal. That is how far back you can scroll, and what a reconnecting page can replay. It defaults to `100000`. Memory is used only as history is produced, so a large value costs nothing until a terminal reaches it. A value above one million is lowered to one million with a warning. `0` keeps nothing beyond the screen.
- A value from `1` to `2000` is raised to `2001` with a warning. Below that depth the browser cannot load older history on demand and keeps its whole buffer instead, so less server history would cost the phone more memory.
- `SCROLLBACK` is the terminal engine's own variable, which is why its name has no prefix and why this server sets no default of its own.
- `PERSIST_SCROLLBACK` keeps each tab's newest 200 lines in the browser, so a reloaded page asks the server only for what it missed. It defaults to `true`. Set `false` to turn it off. Any value other than a boolean stops startup. What the browser stores, and for how long, is in [Security](hardening.md#lines-stored-in-the-browser).

## Network and logs

- `LISTEN_ADDR` is the listen address as `host:port`. The image listens on `:7681`, every interface inside the container. A binary built from source defaults to `127.0.0.1:7681`. The healthcheck asks `/healthz` at the host and port this value names, or on `127.0.0.1` when the host part is empty, `0.0.0.0` or `::`, so changing the port is safe. If you name one address or host name that is not loopback, such as `192.0.2.10:7681`, add it to `ALLOWED_HOSTS` too, or the healthcheck is refused and the container reports `unhealthy`.
- `TRUSTED_PROXIES` is a comma-separated list. Each entry is the address of your reverse proxy, such as `192.0.2.10`, or its network, such as `172.18.0.0/16`. Every machine in that network can claim to be any visitor. Leave it empty if you have no proxy. Only a request from one of them has its `X-Forwarded-For` header read, for the access log's `client_ip` and for the limit on wrong logins. A network leaves out the default gateway and the container's own addresses, because Docker and Podman can hand on strangers under them. While the server cannot read those addresses, no network counts, and it warns. A proxy that reaches the server under one of these needs an entry of its own, and the server warns about it at start. A malformed entry is refused, and so is a network that names everybody, such as `0.0.0.0/0`. A refused entry counts for nothing and does not affect the others. The server warns with its position, counted from 1, never its text. Unset, the log records the direct peer. [How it works](how-it-works.md#logs) has the details.
- `LOG_LEVEL` is `debug`, `info`, `warn` or `error`, in any case. A level offset such as `warn+1` also works. A level above `error` still shows the one line a failed start writes. An unknown value falls back to `info` with a warning. Log timestamps are UTC whatever the container's `TZ`.

No setting's value appears in a startup error or warning. The message names the variable, or the listener for a failure while serving, and a fixed reason, such as the shape it accepts or `port already in use`, because a compose mistake can put a password on the wrong variable.

## A variable you see but do not set

Inside a terminal, `env` shows `WT_SESSION_REAP`. The terminal engine adds it to each terminal's own environment so it can find and stop that terminal's processes. It is not a setting. Do not set it.

## Mounts

Nothing is required. Mount whatever the terminals should reach, and point `WORK_DIR` at it. The example mounts `./work` at `/work`. The container runs as root, so files the terminals create there belong to root on the host.

## Ports

Port `7681` serves the web page, the terminal API, the terminal connections and `GET /healthz`. Change it with `LISTEN_ADDR`, and the healthcheck follows.
