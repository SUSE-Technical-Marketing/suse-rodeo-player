# suse-rodeo-player

The page a student works in during a rodeo lab: the guide and its steps, checks,
the lab's products and terminal in tabs, and an editor. One program for Linux,
with the page inside.

[rodeo-cli](https://github.com/avaleror/rodeo-cli) builds the lab, installs this
player on the lab host and writes its configuration. The player started there and
was rewritten in Go from its Python version.

## Commands

| Command | What it does |
|---|---|
| `front` | the front door: HTTPS for the lab's names, the login, and the lab's own websites. The only part on the network. Refuses to run as root |
| `serve` | the page and its API, on loopback. Runs as root: a track's scripts need it |
| `student --user student` | the terminal, and the files behind the editor tabs, on loopback port 7682. Gives up root for the student |
| `set` | gives the guide variables: a JSON object on standard input, so passwords stay out of the process list |
| `cleanup` | runs the track's own cleanup, see below. For the installer, before it destroys the lab |
| `test` | runs every chapter's setup, check, solve, check and cleanup. It solves the lab |
| `version` | prints the version |

`front`, `serve`, `set`, `cleanup` and `test` read `--config` (default `/etc/rodeo-player/config.json`).

## What a track's scripts can use

- **`agent variable set KEY VALUE`** and **`agent variable get KEY`**, as on
  Instruqt. The guide shows a value with
  `[[ Instruqt-Var key="KEY" hostname="MACHINE" ]]`, or "KEY not set". Without a
  `hostname` it means the lab host. A variable belongs to the machine that set it,
  and no other sees it. Only values from `suse-rodeo-player set` are for all machines.
- **Its environment**: `_SANDBOX_ID`, and what `env_file` and `environment` in the
  configuration have for its machine. The file is read with bash before every
  script, so it may change while the lab runs. It may leave out `export`, but it has
  to be there: without it the script fails and says so. These are not variables of
  `agent`: `agent variable get` does not find them and the guide does not show them.
- **`fail-message TEXT`** shows the student the text and ends the script, which has
  failed. In a subshell, or a script that is not bash, it only ends that part or
  nothing. The script has failed all the same.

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
  `sites`, and the tab says so when it is not there. `${_SANDBOX_DNS}`, with a default
  or without, counts as `${_SANDBOX_ID}.instruqt.io`. Any other address stays as
  it is. The page shows all of them in a frame, a `browser` tab too, so the
  student's own browser must reach them. The front door lets the player frame the
  lab's own sites, whatever they say. For another site that refuses frames the
  track has `new_window: true`.
- **A script's name:** `check-vega` runs on `vega`, as root, in root's home. As on
  Instruqt, the scripts of a kind run one after another, by the machine's name in
  alphabetical order. The first that fails is the last to run, except in a cleanup.
  Each may take the full time. A chapter passes when all its checks do.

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
| `machines` | none | the other machines: a name to `student` and `scripts` (SSH addresses, `[user@]host`; without one, no such tabs or scripts) and `env_file` and `environment`, as below but of that machine |
| `env_file` | none | a file on the lab host with variables for its scripts, `KEY=value` or `export KEY=value`: a full path |
| `environment` | none | variables for the lab host's scripts: a name to a value. They win over the file's, and `HOME` and `KUBECONFIG` below win over both |
| `home`, `kubeconfig` | `/root`, `/root/.rodeo/harvester-kubeconfig` | `HOME` and `KUBECONFIG` of the lab host's scripts |
| `sandbox_id` | | the value of `_SANDBOX_ID`, in the guide and for scripts on all machines |
| `check_timeout` | `120` | seconds a check may take, 10 to 3600 |
| `public_name` | | the player's name on the network, such as `lab.example` |
| `sites` | none | the lab's own websites: a tab's port, `<machine>:<port>` or `<site>.<machine>:<port>`, to `host` (its public name), `upstream` (`http(s)://address[:port]` on the lab network) and, for a site that only answers to its own name there, `upstream_host` (that name) |
| `tab_urls` | none | the same keys, to addresses that students reach without the front door |
| `auth_file` | no login | the login: see below. `front` needs it |
| `front` | | `listen` (`:443`), `public_port` (`443`: the port in the addresses students open; set it too when `listen` has another), `certificate` and `key` (PEM files for all the names; without them it signs its own), `data_dir` (`/var/lib/rodeo-player-front`), `student_port` (`7682`) |
| `terminal_url`, `files_url` | `/terminal`, `/files` | the two parts of `student`; empty for a lab without them |
| `probes` | none | a tab's port, `terminal` or `editor` to an address that answers while it is up: `http(s)://`, or `tcp://host:port`. For another machine, `<machine>:terminal` and so on, and `<site>.<machine>:<port>`. A site needs none: its upstream is probed, unless this has `""` for it |
| `track` | `true` | `false` for a lab without chapters |
| `track_scripts` | `false` | `true` runs the track's own setup and cleanup |
| `lab_tabs` | none | `title`, `type`, `port`, `hostname`, `path`: the tabs where a chapter names none |
| `guide_url` | | a web guide, for a lab without chapters |
| `credentials_file` | none | `[{"label", "user", "password"}]` for the products |

`auth_file` is `{"secret": 64 hexadecimal digits, "token": text}`. The student's
link is `https://<public_name>/enter?t=<token>`, with `public_port` after the name when
that is not 443. `internal/auth` explains the
sign-in.

## The front door

`front` is [Caddy](https://caddyserver.com) as a library, with settings made from
`config.json`: there is no Caddyfile.

- **Names:** give every site a name below the player's, such as
  `rancher.lab.example` for `lab.example`. A site on another domain does not get
  its cookies while it is in a tab, so nobody can sign in there.
- **Certificates:** its own authority is `pki/authorities/local/root.crt` in
  `data_dir`. Certificates it is given have to be for every name, or it does not
  start. It never asks for one on the internet, and reads new files at a restart.
- **Rights:** run it as an account of its own, with systemd's
  `AmbientCapabilities=CAP_NET_BIND_SERVICE` and `StateDirectory=rodeo-player-front`.
  That account must be able to read `config.json`, and needs no access to `auth_file`.

[web/integration/host/config.json](web/integration/host/config.json) is a working
example. A security release of Caddy needs a release of the player: `mise run audit`,
which CI also runs every week, tells.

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
| `mise run integration` | browser tests of a whole lab host: front door, sign-in, SSH |
| `mise run audit` | known vulnerabilities in the Go code this program uses |

`go build` alone gives a program without the page, and `serve` says so.

```text
cmd/suse-rodeo-player/  the command line
internal/config/        the configuration file
internal/track/         reads chapters; variables, buttons and outline of their text
internal/runner/        runs a track's scripts, here and on other machines, and keeps the student's place
internal/machine/       the ssh command line
internal/front/         the front door: Caddy and its settings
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
