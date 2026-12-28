# The player's page

What a student sees in a lab: the guide, the steps and the lab's tabs. Vue 3,
TypeScript and Vite. It only knows the HTTP API of `internal/server` and that of
`internal/files`, which serves the editor tabs (`src/api`). The commands are in the
[main README](../README.md).

In `mise run dev` the terminal tab needs a ttyd on port 7681:
`ttyd -p 7681 -b /terminal -W bash`.

## How it is put together

```text
src/api/         the server's API: types and client
src/lib/         plain functions, no Vue: chapter and step rules, track content, contrast, storage
src/stores/      state, one store per concern (below)
src/composables/ behaviour shared by components
src/components/  header, guide, lab, editor, screens (lobby, cover, complete) and ui
src/styles/      design tokens and shared classes; the rest is in each component
e2e/             browser tests against the real server
integration/     browser tests against a whole lab host: Caddy, login, terminal, SSH
```

| Store | Holds |
|---|---|
| `lab` | the lab as the server last described it, and the connection |
| `guide` | the chapter on screen and the student's place in it |
| `tabs` | the lab's tabs, their frames, pasting into the terminal |
| `progress` | what this browser remembers: ticks, screens seen, attempts |
| `preferences` | theme and layout |
| `health` | whether each part of the lab answers |
| `editors` | a `workspace` per editor tab: its tree, the open file and saving it |
| `session` | nothing of its own beyond the open screen and messages: it follows the lab, starts moves and decides what shows next |

Rules that keep it simple:

- **The server is right.** Show what `lab.state` says and derive the rest. Do
  not copy it into other state.
- **Components read stores and call actions.** Only `session` starts a move or
  opens a screen, and only `lib/storage` touches browser storage.
- **Track HTML enters in one place.** `lib/content` cleans it and `TrackContent`
  shows it. ESLint refuses `v-html` in any other component but the icons.
- **CodeMirror stays in its own download** (`lib/codemirror`, `CodeEditor`), fetched
  with the first editor tab. Import it from nowhere else.
- **A lab frame is never moved or removed**: that would end the terminal session.

## Tests

`regressions.spec.ts` holds bugs that an earlier page had. The browser tests run
the program in `bin/`, or the one that `PLAYER` names.

The integration tests cover what the browser tests stand in for: Caddy with the
sign-in, set up as rodeo-cli does (`integration/host`), ttyd, the files service as
the student, and a second machine over SSH. The products are stand-ins. `integration/run.sh`
starts it all in Linux namespaces, so it needs no root and changes nothing on
your computer. It needs `unshare`, `ip`, `setpriv`, `sshd`, `ssh`, `curl`,
`openssl` and entries for you in `/etc/subuid` and `/etc/subgid` (package
`shadow` or `uidmap`); the first run downloads Caddy and ttyd and checks them. For
one file: `mise exec -- web/integration/run.sh editor.spec.ts`.
Logs and traces are in `test-results/integration`. They do not cover the
installer itself or its systemd units.
