# How web-terminal-server works

This page covers how terminals run and reconnect, what happens at startup and what the logs record. It is for readers who operate the server or want to know what happens underneath.

## Terminals and tabs

The server starts one command per tab in a real pseudo-terminal, the same kind a local terminal window uses, and streams it to the browser. The browser shows the full screen, scrollback, mouse input, colours and clickable links, driven by touch on a phone or a keyboard on a desktop.

Tabs live on the server. Closing the page does not stop what runs in them, and reopening it attaches to the same terminals from any device. Tab names and the split-view layout are stored on the server with the tabs, so a reload or another device shows the same arrangement. The terminals are processes inside the container, so stopping or restarting the container ends them.

Each tab has its own page address. The server gives every terminal a random 8-character name, and the page puts the shown tab's name after a `#`. Bookmark it, paste it into another browser tab, or use the back and forward buttons to return to tabs you looked at. With the split view open, the address holds both tabs separated by a comma, and editing it shows any two open tabs side by side without reloading.

The names are not passwords and give no access by themselves. Opening an address shows that tab. Joining the terminal takes its id, and without `AUTH_PASSWORD` that id alone is enough, as [Security](hardening.md#terminal-ids) explains. A restart gives every new terminal a new name, so an address saved before it no longer matches a tab. Opening one shows the current tab with the notice "That tab is no longer open". The browser tab's title starts with the title of the tab you are looking at, followed by the app's name: `bash · Web Terminal`.

## What a session leaves behind

Whatever `SESSION_CMD` runs can start a child process that outlives its own parent. The kernel hands that orphan to the container's first process. In this image that is [tini](https://github.com/krallin/tini), a small init that collects such processes when they end. If you run the server without the image, start it below an init of your own. A compose file with `init: true` keeps working and is no longer needed.

## Reloading a page

With `PERSIST_SCROLLBACK` on, the browser keeps the newest 200 lines of each terminal. A reload then asks the server only for what was printed while the page was gone. Without it, the terminal comes back empty and loads the whole history the server keeps, and you see it fill in. On a phone that is the normal case. iOS discards background tabs when memory runs low, and returning to one loads the page again. Reconnecting an open page and switching tabs within one page already replay nothing, so the setting changes only a fresh page load.

On the first reconnect, the stored lines are checked against the running server. They are cleared if they came from an earlier run, because a restarted server numbers its output from the start again. A restart usually leaves that terminal gone. The stored lines are then discarded rather than shown behind a "Session ended" banner. What is stored, and the privacy side of it, is in [Security](hardening.md#lines-stored-in-the-browser).

## Startup failures

A startup failure ends with exactly one final `ERROR` line, `web-terminal-server exited with error`. A listener that fails while serving can log a retried `ERROR` line before it. A `LOG_LEVEL` above `error`, such as `error+1`, hides every other log line and still shows this one. Its `error` field carries the remedy, and its `stage` field names the step that failed:

| `stage` | What failed |
| --- | --- |
| `config` | The environment is invalid, such as a bad `WORK_DIR`, an empty `SESSION_CMD`, or an unreadable `PERSIST_SCROLLBACK`, `SCROLLBACK`, `MAX_SESSIONS` or `IDLE_TIMEOUT`. |
| `static` | The bundled web page or its Content-Security-Policy is unusable. This is a build defect, not a setting, and no environment change fixes it. |
| `listen` | The address in `LISTEN_ADDR` could not be bound. |
| `serve` | The HTTP server stopped with an error while running, such as the listener failing to accept connections. |
| `unknown` | A failure no step claimed. |

Key log searches on `stage` rather than on the message text. The values are a stable contract with a test behind them, and the wording is not.

No setting's value appears in that final line, in a startup warning or in a listener error the server logs while it runs, whether startup accepted the value or refused it. Each names the variable, or the listener for a failure while serving, and a fixed reason, such as the shape it accepts or `port already in use`, because a compose mistake can put a password on the wrong variable. The promise covers those messages only. The `web-terminal-server listening` line at `info` records the settings it started with (the address, the command, `WORK_DIR`, the scrollback depth and the idle timeout), and Go's own resolver debugging at level 2 (`GODEBUG=netdns=2`, `go+2` or `cgo+2`) prints the host names it looks up.

## Logs

The server writes one structured log line per request, with UTC timestamps whatever the container's `TZ`. It has no metrics endpoint.

Each request line records a `client_ip`. With `TRUSTED_PROXIES` unset, that is the direct peer and any `X-Forwarded-For` header is ignored, so the logged address cannot be faked. That is right when the server is reached directly. Behind a reverse proxy the direct peer is the proxy, so set `TRUSTED_PROXIES` to its address or its network, for example `192.0.2.10` or `172.18.0.0/16`. Only a request whose peer is in that set has its `X-Forwarded-For` read. A refused entry counts for nothing: the server logs its position, and startup goes on. [Configuration](configuration.md#network-and-logs) says what is refused.

A terminal that attaches successfully through the `/ws` handshake gets no request line. The handshake ends the HTTP exchange, so such a line could only be written when the connection closes. It would carry a duration as long as the session and a status the server never sent. Every attach attempt is recorded separately as `terminal attach attempt`, before the handshake runs, with a shortened terminal id, the client address and the request id. That record is the audit trail for anyone presenting a terminal id.

A refused handshake keeps its request line with its real status. Examples are a rejected `Host`, a cross-origin request, missing credentials, or a plain HTTP request with no upgrade headers. That is what to search for when a browser cannot attach.

## Healthcheck

The image runs `web-terminal-server health` every 30 seconds. It asks `/healthz` at the address in `LISTEN_ADDR`, or on `127.0.0.1` when the host part is empty, so moving the listener keeps the check working. The server counts itself ready once its listener is bound, and not ready from the moment a shutdown begins. `/healthz` needs no login, so the check sends none. [Knowing the app is alive](monitoring.md#knowing-the-app-is-alive) gives the answers and who is told.

## Routes

- `/` serves the web page. A tab's own address only adds a `#` fragment, which the browser never sends, so it needs no route of its own and passes the same login.
- `/ws?session=<id>` is the terminal connection, one WebSocket per terminal.
- `/api/sessions` creates, lists and closes terminals. It creates six at once and then one more each second.
- `/api/sessions/{id}/pinned-title` names a terminal. `PUT` sets the name and `DELETE` returns to the automatic one.
- `/api/sessions/{id}/seen` marks a terminal's status as read for every open page.
- `/api/sessions/events` streams terminal status to the page.
- `/healthz` reports readiness, answers `GET` and `HEAD` only, and needs no login.

A request that opens a WebSocket, or that has a method other than `GET`, `HEAD`, `OPTIONS` or `TRACE`, has to prove it comes from the page itself, or it is refused with `cross_origin_refused`. It passes with `Sec-Fetch-Site: same-origin`, which a browser sends with a write to an `https` or `localhost` address, or, with no `Sec-Fetch-Site`, with an `Origin` equal to the address it was sent to on a host name or IP that `ALLOWED_HOSTS` lists. A WebSocket passes by that `Origin` on every host the server answers for. A script that writes or opens a WebSocket sends one of those headers.

A refusal from the server itself is a JSON body with `code`, `message`, `remediation` and `request_id`: `unauthorized` (401, a missing or wrong login while a password is set, sent with the Basic `WWW-Authenticate` challenge), `host_not_allowed` (403), `cross_origin_refused` (403), `too_many_auth_failures` (429, too many [wrong logins](configuration.md#login) from this address or from all together; its body also carries `retry_after_ms`, the wait the `Retry-After` header gives, in milliseconds), `non_canonical_path` (400, any path with a doubled slash, or a `.` or `..` segment, `%2e` spellings of a dot included, answered before the login check), `method_not_allowed` (405) and `internal_error` (500). `remediation` says what to change before trying again. The terminal routes answer the same JSON body with codes of their own, such as `session_unknown` (404) for a terminal id that was closed or never existed, `session_limit` (409) for a new terminal past `MAX_SESSIONS`, and `session_rate_limited` (429, with the same wait) for more than six new terminals at once or one more each second. [The engine's list of them](https://github.com/cplieger/web-terminal-engine/blob/main/docs/sessions.md#refusals) gives each one's status. A request to `/ws` that is not a WebSocket upgrade still gets a plain-text `426`.

## What this repository holds

The terminal itself is two shared libraries by the same author, [web-terminal-engine](https://github.com/cplieger/web-terminal-engine), the Go engine and its browser renderer, and [web-terminal-ui](https://github.com/cplieger/web-terminal-ui), the touch-first interface. This repository's server is a small Go program that starts each terminal, serves the bundled page and applies the security settings described in [Security](hardening.md). The page passes the terminal the toasts and screen-reader announcements of [@cplieger/ui](https://github.com/cplieger/ui), so a copy, a paste or a failure is shown and spoken. The engine uses that library's check to decide which terminal links can be opened. web-terminal-ui builds the split view's divider on that library's splitter.

A screen reader reads a long paste's progress once, when it starts. The count keeps moving on screen. If you cancel the paste, it reads "Paste cancelled". A failed start, or a terminal that cannot be opened, closed, renamed or moved, is read at once, ahead of anything else. Its error toast stays until you dismiss it.

Two other apps run on the same engine. [Web Terminal for Kiro](https://github.com/cplieger/web-terminal-kiro) is a touch-first, multi-tab terminal wired to the Kiro CLI, on desktop or phone. [marotte](https://github.com/cplieger/marotte) puts Kiro in your browser as a self-hosted agentic IDE, with chat, a file editor, a terminal and git in one tab.
