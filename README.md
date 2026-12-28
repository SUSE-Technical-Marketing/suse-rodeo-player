# suse-rodeo-player

The page a student works in during a rodeo lab: the guide and its steps, checks,
the lab's products and terminal in tabs, and an editor. One program for Linux,
with the page inside.

[rodeo-cli](https://github.com/avaleror/rodeo-cli) builds the lab, installs this
player on the lab host and writes its configuration. The player started there and
was rewritten in Go from its Python version.

> **Status:** replaces the Python player, its files service and ttyd. Caddy (HTTPS
> and the public names) is still a separate program, set up by rodeo-cli.
> rodeo-cli does not install this player yet.

## Commands

| Command | What it does |
|---|---|
| `serve` | the page and its API, on loopback. Runs as root: a track's scripts need it |
| `student --user student` | the terminal, and the files behind the editor tabs, on loopback port 7682. Gives up root for the student |
| `set` | gives the guide variables: a JSON object on standard input, so passwords stay out of the process list |
| `test` | runs every chapter's setup, check, solve, check and cleanup. It solves the lab |
| `version` | prints the version |

`serve`, `set` and `test` read `--config` (default `/etc/rodeo-player/config.json`).
A track's scripts also get an `agent` command, for `agent variable set KEY VALUE`.

## What the installer writes

The player only reads these files. **They are the contract with rodeo-cli:** an
unknown key is an error, so a change here needs a release of both.

| Key in `config.json` | Default | Meaning |
|---|---|---|
| `track_dir` | required | the track: `NN-slug/assignment.md` and its scripts |
| `state_dir` | required | progress and variables; root only |
| `title` | `SUSE Virtualization Rodeo` | the lab's name |
| `listen`, `port` | `127.0.0.1`, `8680` | loopback only |
| `host` | `kvm-host` | picks the scripts (`check-<host>`); editor tabs with this hostname open files here |
| `home`, `kubeconfig` | `/root`, `/root/.rodeo/harvester-kubeconfig` | `HOME` and `KUBECONFIG` of the scripts |
| `sandbox_id` | | the value of `_SANDBOX_ID` in the guide |
| `check_timeout` | `120` | seconds a check may take, 10 to 3600 |
| `tab_urls` | | a tab's port to the address the browser opens |
| `terminal_url`, `files_url` | `/terminal`, `/files` | where the front door puts the two parts of `student`; empty for a lab without them |
| `auth_file`, `hosts` | no login | the login: see below; `hosts` has `player` and one name per product |
| `probes` | none | a tab's port, `terminal` or `editor` to an address that answers while it is up |
| `track` | `true` | `false` for a lab without chapters |
| `lab_tabs` | none | `title`, `type`, `port`, `hostname`, `path`: the tabs where a chapter names none |
| `guide_url` | | a web guide, for a lab without chapters |
| `credentials_file` | none | `[{"label", "user", "password"}]` for the products |

`auth_file` is `{"secret": 64 hexadecimal digits, "token": text}`. The student's
link is `https://<hosts.player>/enter?t=<token>`. The front door must ask
`/_auth` about every request, with `X-Forwarded-Host`, `X-Forwarded-Uri` and
`X-Forwarded-For`; [web/integration/host](web/integration/host) has a working
Caddyfile and `config.json`. It must pass on the `Host` header: the terminal
refuses pages of any other host. `internal/auth` explains the sign-in.

## Work on it

You need [mise](https://mise.jdx.dev), which installs the exact Go, Bun, Node and
golangci-lint versions.

```bash
mise install
mise run browser     # download the test browser, once
mise run backend     # the player on a sample lab, port 8680
mise run dev         # in another terminal: the page with live reload; open its address
```

| Command | What it does |
|---|---|
| `mise run build` | build the page and `bin/suse-rodeo-player` |
| `mise run check` | lint, types and unit tests, of Go and page |
| `mise run e2e` | browser tests of page and player |
| `mise run integration` | browser tests of a whole lab host: Caddy, sign-in, SSH |

`go build` alone gives a program without the page, and `serve` says so.

```text
cmd/suse-rodeo-player/  the command line
internal/config/        the configuration file
internal/track/         reads chapters; variables, buttons and outline of their text
internal/runner/        runs a track's scripts and keeps the student's place
internal/server/        the page's API, lab health and the lock
internal/auth/          cookies, tickets, and the limit on wrong links
internal/files/         the editor tabs' files, here and over SSH
internal/terminal/      the student's shells, over a websocket
internal/account/       gives up root for the student
internal/vars/          the guide's variables and the `agent` command
web/                    the page (Vue 3); see web/README.md
```

`internal/track/testdata/golden.json` holds what the Python version made of a real
track and of headings in six languages. It is a reference: do not regenerate it.

## Release

Push a tag such as `v0.1.0`. CI tests it, then publishes programs for x86-64 and
arm64, the licences of the code in them, and `SHA256SUMS`. An installer pins the
version and its checksum. `VERSION=0.1.0 mise run release` builds the same files
locally.
