# Write a track

A track is a folder with a folder for each chapter. The one in these pages is
[example-track](example-track): copy it to begin with. The format is
Instruqt's.

```text
example-track/
  01-your-own-page/
    assignment.md        the chapter's text and tabs
    setup-kvm-host       prepares the lab for this chapter
    check-kvm-host       tests what the student did
    solve-kvm-host       does it for a student who skips the chapter
  02-a-new-release/
  03-look-around/        a chapter without scripts
```

Its website tab needs a web server on the lab host that serves `~/website` on port
8080: the track does not start one.

Chapters come in the order of their folders: a number, a dash and a name in small
letters, digits and dashes.

## The text

`assignment.md` starts with settings between two lines of `---`. The rest is Markdown.

```markdown
---
title: "Chapter 1: Your own page"
teaser: Change a website and see it live.
difficulty: basic
tabs:
- title: Website
  type: service
  port: 8080
---
# Chapter 1: Your own page

The town's **spring fair** opens tomorrow.

# Task 1: Look at the site

[button label="Open the website"](tab-0)
```

The headings at the top level (`# Title`, or a title above a line of `=====`) make
the steps:

| Heading | What it becomes |
|---|---|
| `Chapter 1: Name`, as the first one | the story at the opening of the chapter |
| `Task 1: Name` or `Step 1: Name` | a step |
| `Bonus: Name`, or one that ends in `(optional)` | an optional step |
| one with the word `credentials` | a card above the steps |
| `Why ...`, `More information` | "About this chapter", also shown when the chapter is complete |
| any other | part of the step that comes after it, or of the last step |

These words are also known in Chinese, Japanese, Italian, Portuguese and Spanish. A
chapter without tasks is one step.

Also in the text:

- `[button label="Open the editor"](tab-1)` opens a tab. The first tab is `tab-0`.
- `[[ Instruqt-Var key="RELEASE" hostname="kvm-host" ]]` shows a value that a script has
  set. See [variables](#what-a-tracks-scripts-can-use).
- A code block has a **Copy** button. Words after its language, with commas and no spaces,
  change that: `run`, as in ` ```bash,run `, adds **Paste in terminal**, and `nocopy`
  takes **Copy** away. `wrap` breaks long lines instead of scrolling sideways, and
  `line-numbers` numbers the lines; a copy does not have the numbers. Mark only commands
  with `run`, not output or a file's text.
- A quote that starts with `[!NOTE]`, `[!TIP]`, `[!IMPORTANT]`, `[!WARNING]` or
  `[!CAUTION]` is a coloured note.
- A `<style>` block styles the text of its chapter, and nothing else on the page. The
  fonts `SUSE` and `SUSE Mono` are there. A stylesheet from another site is not loaded.

## Other languages

The chapters beside the scripts are in English. A folder per other language has the texts,
under the same names:

```
my-track/
├── 01-your-own-page/
│   ├── assignment.md
│   └── check-vega
└── languages/
    ├── es/01-your-own-page/assignment.md
    └── pt-br/01-your-own-page/assignment.md
```

The folder's name is the language's code in small letters, such as `es`, `pt-br` or `zh-tw`.
The player then has a language button. It starts with the language that the browser asks
for, and a student can choose another at any moment.

- Translate the `title`, the `teaser`, the titles of the tabs and the text. Everything else,
  scripts and pictures included, comes from the English chapter.
- Keep the same tabs, in the same order, and the same number of steps. A chapter that is
  missing or differs in this is shown in English, and the player's log says why.
- The headings that make a step have translations in Italian, Portuguese, Spanish, Chinese
  and Japanese, such as `# Tarea 1: ...`. In another language, keep `# Task 1: ...`.

The player's own buttons and messages are in English only.

## The tabs

| `type` | Shows | Its settings |
|---|---|---|
| `terminal` | a shell, as root unless `cmd` says otherwise | `hostname`, `cmd` |
| `code` | an editor for one folder | `hostname`, `path` (`/...` or `~/...`) |
| `service` | a website of the lab | `hostname`, `port`, `path` |
| `website` | any website | `url`, `new_window` |
| `browser` | a website from `virtualbrowsers` in the track's `config.yml` | `hostname` (its name there), `new_window` |

Every tab has a `title`. Without a `hostname` it is about the lab host.
A chapter without tabs gets those of the lab's configuration.

**Terminal and editor tabs** are root's, as on Instruqt. In a terminal tab, `cmd` starts something else, and the terminal ends with that.
So this one is a student's:

```yaml
- title: Terminal
  type: terminal
  hostname: kvm-host
  cmd: su - student
```

The account has to be there. The editor stays root's, and leaves a file its owner. A lab
can keep root for itself: with `"root_tabs": false` in its
[configuration](configuration.md) every terminal and editor is the student's, whatever
`cmd` says.

`~` in an editor's `path` is the home of whoever the editor works as: root, or the
student with `"root_tabs": false`. Beside a student's terminal, give the editor the full
path, such as `/home/student/website`.

**A website or browser tab:** an address of Instruqt's,
`https://rancher.manager.${_SANDBOX_ID}.instruqt.io`, is `rancher.manager:443` in
`sites` of the [configuration](configuration.md), and the tab says so when it is not there. `${_SANDBOX_DNS}`, with a default
or without, counts as `${_SANDBOX_ID}.instruqt.io`. Any other address stays as
it is. The page shows all of them in a frame, a `browser` tab too, so the
student's own browser must reach them. The front door lets the player frame the
lab's own sites, whatever they say. For another site that refuses frames the
track has `new_window: true`.

## The scripts

Scripts are next to the text, called `<kind>-<machine>`. The lab host is `kvm-host`,
unless the configuration says otherwise. They run as root.

| Kind | When it runs | When it fails |
|---|---|---|
| `setup` | when the student gets to the chapter, who can read its story meanwhile | the chapter does not start; the student can try again |
| `check` | at **Check my work** | the student sees its output |
| `solve` | when the student skips the chapter, and in `test` | the skip stops there |
| `cleanup` | after the chapter | the student moves on |

A check may take 120 seconds unless the configuration says otherwise, the others
30 minutes. A script fails when it ends with another code than 0, or uses
`fail-message`:

```bash
#!/bin/bash
grep -qi '<h1>.*spring fair.*</h1>' ~/website/index.html || fail-message "The heading does not mention the spring fair."
```

- **Say what is missing**, in the student's words. It is all they see of the check.
- **A setup that passed never runs again**, on that machine. After a failure the student
  can try again: only the script that failed, and those that did not run yet.
- **Without a check** the button says **Next chapter**.
- **Without a solve** skipping the chapter leaves its work undone.

## What a track's scripts can use

- **`agent variable set KEY VALUE`** and **`agent variable get KEY`**, as on
  Instruqt. The guide shows a value with
  `[[ Instruqt-Var key="KEY" hostname="MACHINE" ]]`, or "KEY not set". Without a
  `hostname` it means the lab host. A variable belongs to the machine that set it,
  and no other sees it. Only values from `suse-rodeo-player set` are for all machines.
  The lab can also show a user and password from variables under **Credentials**: see
  `credential_variables` in the [configuration](configuration.md).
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
`cleanup-<machine>`, build the lab as a whole. The setup starts with the player, runs
once, and nobody gets in until it passed on every machine. They only run with
`"track_scripts": true`: an installer that builds the lab itself would do the work
twice.

## Labs with several machines

The player runs in one place, the lab host, and reaches the lab's other machines
with SSH. A track names a machine in two ways:

- **A tab's `hostname`:** a terminal or editor opens there, with root's key. A service tab shows that machine's port.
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

## Try it

On a lab host, this runs every chapter's setup, check, solve, check and cleanup, and
shows how each ended. It leaves the lab solved, and the student's progress as it was.

```bash
sudo suse-rodeo-player test --expect expect.yml
```

A check that passes before the work is done tests nothing. `expect.yml` says what the
first check of a chapter must do: `pass`, `fail` or `any`. Without the file it may do
either. `--keep-going` does not stop at the first chapter that fails.

```yaml
first_check:
  01-your-own-page: fail
  02-a-new-release: fail
```
