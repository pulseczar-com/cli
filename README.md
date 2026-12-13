# PulseCzar CLI

[![CI](https://github.com/pulseczar-com/cli/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/pulseczar-com/cli/actions/workflows/ci.yml?query=branch%3Amain)

`pulseczar` is a command-line tool for your [PulseCzar](https://pulseczar.com) monitors and incidents: one binary, nothing else to install.

## Quick start

```sh
brew install pulseczar-com/tap/pulseczar
pulseczar auth login
pulseczar
```

The last command shows the home screen: your account and your monitors, problems first. No Homebrew? See the other ways to [install](#install). The [CLI guide](https://pulseczar.com/cli) has the same steps.

## Install

Pick one. Each installs the same program.

**Homebrew** (recommended, macOS and Linux). This also sets up shell completion.

```sh
brew install pulseczar-com/tap/pulseczar
```

**Install script** (macOS and Linux, and good for CI). It checks the checksum and needs no sudo. It installs to `~/.local/bin`. Set `PULSECZAR_BIN_DIR` for another folder, or `PULSECZAR_VERSION` for a version other than the latest.

```sh
curl -fsSL https://pulseczar.com/install.sh | sh
```

**Go** (1.26 or newer):

```sh
go install github.com/pulseczar-com/cli/cmd/pulseczar@latest
```

**Windows or manual install**: get the archive for your system from [GitHub Releases](https://github.com/pulseczar-com/cli/releases) and put `pulseczar` on your `PATH`. Windows gets a zip.

The program is not signed on macOS yet. Homebrew removes the quarantine flag for you. After a manual download, run `xattr -d com.apple.quarantine pulseczar` if macOS blocks it.

**Shell completion**: Homebrew sets it up. For other installs, run `pulseczar completion --help` and follow the steps for your shell.

## Sign in

```sh
pulseczar auth login
```

The command shows a code. Press Enter to open PulseCzar in your browser. Sign in if asked, type the code, choose **Read only** or **Read and write**, and approve. Over SSH, or when input is not a terminal, the command prints the address and the code and opens nothing; open the address on any device.

The command then saves a token to `~/.config/pulseczar/config.json` (mode 0600). No token is shown on the web. The token is named after this computer, and signing in again here replaces it. Log out a device any time on your PulseCzar account page.

| | |
| --- | --- |
| `pulseczar auth status` | Show the account you are signed in to. |
| `pulseczar auth token` | Print the token in use (`PULSECZAR_TOKEN`, else the saved token) and nothing else. |
| `pulseczar auth logout` | Revoke the token on the server and delete it from this computer. |
| `PULSECZAR_TOKEN` | Use this token instead of the saved one (for CI and scripts). |
| `PULSECZAR_URL` | Use another PulseCzar server, such as a local one. It must be `https://`; `http://` works only for localhost. |

## Use with an AI agent

Tell your AI agent: read `https://raw.githubusercontent.com/pulseczar-com/cli/main/SKILL.md` and follow it. The agent installs the CLI, then asks you to approve the sign-in. The steps are in [SKILL.md](SKILL.md).

## Use in CI

1. Sign in once on your computer with `pulseczar auth login`. Choose **Read only** unless the job changes monitors.
2. Run `pulseczar auth token` and store the output as the CI secret `PULSECZAR_TOKEN`.

A token expires after 90 days without use.

## Commands

| Command | What it does |
| --- | --- |
| `pulseczar` | The home screen: your account and your monitors, problems first. |
| `status` | Whether your monitors are up, with the counts. |
| `monitors [--status up\|down\|stale\|paused\|new]` | List your monitors (`monitors list` or `monitors ls` do the same). |
| `monitors show <monitor>` | One monitor, with its recent incidents. |
| `monitors create <url> [--name <name>] [--every 5m]` | Add a website monitor. |
| `monitors create --heartbeat --name <name> --every 1d [--grace 1h]` | Add a cron job monitor. It alerts when a ping is late. |
| `monitors update <monitor> [--name <name>] [--every 1m] [--grace 10m] [--url <url>]` | Change a monitor's name, interval, grace (heartbeat only) or address (website only). It keeps everything else, its history and its ping URL. |
| `monitors pause <monitor>` / `monitors resume <monitor>` | Stop a monitor, or start it again. |
| `monitors snooze <monitor> [1h\|24h\|next\|forever]` | Hold alerts (1h if you give no length). The monitor keeps checking. |
| `monitors unsnooze <monitor>` | Turn alerts back on. |
| `incidents [--open] [--since 24h] [--monitor <monitor>]` | Incidents, newest first, 25 to a page. On a terminal the last line is the command for the next page (`--cursor`). |
| `incidents show <id>` | One incident and the locations that saw it. |
| `open [monitor]` | Open the monitor dashboard, or one monitor, in your browser. |

- `<monitor>` is a monitor's id, its name, or the start of its name, in any case. When two monitors match, the command fails and lists both.
- Changes need a **Read and write** sign-in.
- Heartbeat names are not unique. List first; a second create makes a second monitor.
- To read a heartbeat's ping URL in a script, run `pulseczar monitors show <monitor> --json | jq -r .ping_url`.
- `monitors --status` cannot be used with `--json`. To filter the JSON, use jq, such as `pulseczar monitors list --json | jq '.monitors[] | select(.status == "down")'`. A new monitor has `is_new` set.
- `pulseczar <command> --help` shows every flag, with examples.

## Status bar

`pulseczar status --line` prints one short line for a status bar, such as `PulseCzar ● 1 down · 1 stale`. The text is the status the web header shows. It always exits 0, so a bar shows `PulseCzar ? offline` or `PulseCzar ○ signed out`, never an empty entry. `--line` cannot be used with `--json`.

- The answer is cached for 30 seconds in `os.UserCacheDir()/pulseczar/`, so one computer makes at most two calls a minute, however many bars run the command. When the call fails, a cache under an hour old shows with its age (`· 6m ago`).
- The call has a 2-second timeout. A refused token shows `PulseCzar ○ sign in again`.
- Color is on unless `NO_COLOR` is set or `TERM=dumb`, even when piped, because a bar runs the command in a pipe.
- `auth login` and `auth logout` delete the cache.

Claude Code, in `~/.claude/settings.json` (or append the output to an existing status line script):

```json
{ "statusLine": { "type": "command", "command": "pulseczar status --line", "refreshInterval": 30 } }
```

Herdr (terminal), in `~/.config/herdr/config.toml`:

```toml
[ui]
tab_bar_right = [ { type = "command", command = "pulseczar status --line", interval_seconds = 30, timeout_seconds = 3 } ]
```

tmux, in `~/.tmux.conf`:

```tmux
set -g status-right '#(NO_COLOR=1 pulseczar status --line)'
```

## Output

- On a terminal: colored status dots, human labels and relative times ("2 minutes ago"). Green, red, yellow and gray use the PulseCzar colors when `COLORTERM` is `truecolor` or `24bit`, or `TERM` names `256color`. Other terminals get the 16 standard colors. Color stops when `NO_COLOR` is set or `TERM=dumb`.
- Piped: a compact form that is quick for a script or agent to read.

  ```
  count: 2
  monitors[2]{id,name,status,uptime_24h}:
    7K3M9XQ2T4VB,Marketing site,up,99.98%
    B2C4D6F8G1H3,"Checkout, API",down,87.5%
  ```

- `--json`: the API body, unchanged.

The status is the word the web shows: Up, Down, Stale, Paused or New. A monitor with no result yet is New, never Up.

Errors go to stderr as `error:` and `code:` lines. On a terminal they show as a red `✗` line and a hint instead. `pulseczar --version` prints the build version. Exit codes: 0 ok, 1 error, 2 usage, 4 not signed in or not allowed.

## Develop

Before you open a pull request, read [CONTRIBUTING.md](CONTRIBUTING.md).

```sh
go test ./...                      # runs against a fake server; nothing calls production
go test ./internal/cli -update     # rewrite the golden files after a change you meant to make
```

## Release

Push a tag such as `v1.2.3`. The workflow in `.github/workflows/release.yml` runs the tests, then GoReleaser, which builds the archives and `pulseczar_<version>_checksums.txt` and creates the GitHub release. A tag with a suffix (`v1.2.3-rc.1`) makes a pre-release. When the repository secret `HOMEBREW_TAP_DEPLOY_KEY` is set, GoReleaser also pushes the cask to `pulseczar-com/homebrew-tap` over SSH; without it the cask is built and not pushed.
