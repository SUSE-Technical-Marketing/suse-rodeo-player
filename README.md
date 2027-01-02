# suse-rodeo-player

The page a student works in during a rodeo lab: the guide and its steps, checks,
the lab's products and terminal in tabs, and an editor. One program for Linux,
with the page inside.

[rodeo-cli](https://github.com/avaleror/rodeo-cli) builds the lab, installs this
player on the lab host and writes its configuration. The player started there and
was rewritten in Go from its Python version.

![The guide with its steps on the left, the lab's website on the right](docs/images/guide.png)

## Commands

| Command | What it does |
|---|---|
| `front` | the front door: HTTPS for the lab's names, the login, and the lab's own websites. The only part on the network. Refuses to run as root |
| `serve` | the page and its API, on loopback. Runs as root: a track's scripts need it |
| `student --user student` | the terminals and the files behind the editor tabs of a lab that gives no root, on loopback port 7682. Gives up root for the student |
| `set` | gives the guide variables: a JSON object on standard input, so passwords stay out of the process list |
| `cleanup` | runs the [track's own cleanup](docs/writing-a-track.md#what-a-tracks-scripts-can-use). For the installer, before it destroys the lab |
| `test` | runs every chapter's setup, check, solve, check and cleanup. It solves the lab |
| `version` | prints the version |

`front`, `serve`, `set`, `cleanup` and `test` read `--config` (default `/etc/rodeo-player/config.json`).

## Read more

- [What the student sees](docs/student.md): the page, in pictures
- [Write a track](docs/writing-a-track.md): chapters, tabs, scripts, variables, labs with several machines
- [Configuration](docs/configuration.md): **every key of `config.json`, the contract with rodeo-cli**, and the front door
- [The page's code](web/README.md)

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
| `mise run screenshots` | take the pictures in `docs/images` again, after a change to the page |
| `mise run audit` | known vulnerabilities in the Go code this program uses |

`go build` alone gives a program without the page, and `serve` says so.

```text
cmd/suse-rodeo-player/  the command line
internal/config/        the configuration file
internal/track/         reads chapters and their translations; variables, buttons and outline of their text
internal/runner/        runs a track's scripts, here and on other machines, and keeps the student's place
internal/machine/       the ssh command line
internal/front/         the front door: Caddy and its settings
internal/server/        the page's API, lab health and the lock
internal/auth/          cookies, tickets, and the limit on wrong links
internal/files/         the editor tabs' files, here and over SSH
internal/terminal/      the shells in the page, over a websocket
internal/account/       gives up root for the student
internal/vars/          the guide's variables and the `agent` command
web/                    the page (Vue 3); see web/README.md
```

`internal/track/testdata/golden.json` holds what the Python version made of a sample
chapter and of headings in six languages. It is a reference: do not regenerate it.

## Release

Push a tag such as `v0.1.0`. CI tests it, then publishes programs for x86-64 and
arm64, the licences of the code in them, and `SHA256SUMS`. An installer pins the
version and its checksum. `VERSION=0.1.0 mise run release` builds the same files
locally.
