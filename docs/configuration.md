# Configuration

For who builds an installer, such as rodeo-cli.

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
| `track_scripts` | `false` | `true` runs the track's own setup and cleanup. The setup starts with `serve`, so start that once, when all it needs is there |
| `troubleshoot` | `false` | `true` adds a **Troubleshoot** button to the top bar: root terminals on the lab host and on every machine with `scripts`, and what each script last said. **Whoever has the lab link then has root and can read the lab's passwords** |
| `root_tabs` | `true` | terminal and editor tabs are root's, on the lab host and on every machine with `scripts`, and a terminal starts what its tab has in `cmd`. `false` makes them all the student's and ignores `cmd`: for a lab that gives no root |
| `lab_tabs` | none | `title`, `type`, `port`, `hostname`, `path`, `cmd`: the tabs where a chapter names none |
| `guide_url` | | a web guide, for a lab without chapters |
| `credentials_file` | none | `[{"label", "user", "password"}]` for the products |
| `credential_variables` | none | `[{"label", "machine", "user", "password"}]`, for sign-ins that the track's scripts make up: `user` and `password` are names of variables that scripts on `machine` set (without it: on the lab host). Shown after those of `credentials_file`, each once both its variables have a value |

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

[web/integration/host/config.json](../web/integration/host/config.json) is a working
example. A security release of Caddy needs a release of the player: `mise run audit`,
which CI also runs every week, tells.
