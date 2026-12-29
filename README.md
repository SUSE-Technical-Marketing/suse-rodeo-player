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
| `cleanup` | runs the track's own cleanup, see below. For the installer, before it destroys the lab |
| `test` | runs every chapter's setup, check, solve, check and cleanup. It solves the lab |
| `version` | prints the version |

`serve`, `set`, `cleanup` and `test` read `--config` (default `/etc/rodeo-player/config.json`).

## What a track's scripts can use

- **`agent variable set KEY VALUE`** and **`agent variable get KEY`**, as on
  Instruqt. The guide shows a value with
  `[[ Instruqt-Var key="KEY" hostname="MACHINE" ]]`, or "KEY not set". Without a
  `hostname` it means the lab host. A variable belongs to the machine that set it,
  and no other sees it. Only values from `suse-rodeo-player set` are for all machines.
- **`fail-message TEXT`**: the script has failed, whatever its exit code.

They work in a script and in what it runs, not in the student's terminal.

**The track's own scripts**, `track_scripts/setup-<machine>` and
`cleanup-<machine>`, build the lab as a whole. The setup runs once, before the
first chapter's, and nobody gets in until it passes. They only run with
`"track_scripts": true`: an installer that builds the lab itself would do the work
twice.

## Labs with several machines

The player runs in one place, the lab host, and reaches the lab's other machines
with SSH. A track names a machine in two ways:

- **A tab's `hostname`:** a terminal or editor tab opens there, with the student's
  key. A service tab shows that machine's port.
- **A tab with a website:** `type: website` has a `url`, and `type: browser` names one
  of the `virtualbrowsers` in the track's `config.yml`. An address of Instruqt's,
  `https://rancher.manager.${_SANDBOX_ID}.instruqt.io`, is `rancher.manager:443` in
  `tab_urls`, and the tab says so when it is not there. Any other address stays as
  it is. The page shows all of them in a frame, a `browser` tab too, so the
  student's own browser must reach them. For a site that refuses frames the track
  has `new_window: true`.
- **A script's name:** `check-vega` runs on `vega`, as root, in root's home. All
  scripts of a kind run at the same time, so one may wait for what another does. A
  chapter passes when all its checks do.

A machine needs `sshd`, `bash`, coreutils and util-linux. Its key must already be
in place: nothing asks for a password. **A name that the configuration does not have is an
error at startup**, because a check that never runs would count as passed. So a
chapter's folder may not hold a stray `check-vega.sh` or `setup-kvm-host.bak`.

When the connection breaks or a script takes too long, the script on the machine
is killed. What it started with `setsid` stays, as on the lab host.

## What the installer writes

The player only reads these files. **They are the contract with rodeo-cli:** an
unknown key is an error, so a change here needs a release of both.

| Key in `config.json` | Default | Meaning |
|---|---|---|
| `track_dir` | required | the track: `NN-slug/assignment.md` and its scripts |
| `state_dir` | required | progress and variables; root only |
| `title` | `SUSE Virtualization Rodeo` | the lab's name |
| `listen`, `port` | `127.0.0.1`, `8680` | loopback only |
| `host` | `kvm-host` | what the track calls the lab host itself |
| `machines` | none | the other machines: a name to `student` and `scripts` (SSH addresses, `[user@]host`; without one, no such tabs or scripts) and `environment` (variables for its scripts) |
| `home`, `kubeconfig` | `/root`, `/root/.rodeo/harvester-kubeconfig` | `HOME` and `KUBECONFIG` of the lab host's scripts |
| `sandbox_id` | | the value of `_SANDBOX_ID` in the guide |
| `check_timeout` | `120` | seconds a check may take, 10 to 3600 |
| `tab_urls` | | a tab's port, `<machine>:<port>` or `<site>.<machine>:<port>`, to the address the browser opens |
| `terminal_url`, `files_url` | `/terminal`, `/files` | where the front door puts the two parts of `student`; empty for a lab without them |
| `auth_file`, `hosts` | no login | the login: see below; `hosts` has `player` and one name per product |
| `probes` | none | a tab's port, `terminal` or `editor` to an address that answers while it is up: `http(s)://`, or `tcp://host:port`. For another machine, `<machine>:terminal` and so on, and `<site>.<machine>:<port>` |
| `track` | `true` | `false` for a lab without chapters |
| `track_scripts` | `false` | `true` runs the track's own setup and cleanup |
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
internal/runner/        runs a track's scripts, here and on other machines, and keeps the student's place
internal/machine/       the ssh command line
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
