---
name: pulseczar
description: Use when the user wants to check or manage their PulseCzar monitors and incidents from the terminal with the pulseczar CLI.
---

# PulseCzar CLI

`pulseczar` reads and changes PulseCzar monitors and incidents. Full details are in the [README](https://github.com/pulseczar-com/cli#readme).

## 1. Check first

Run `pulseczar --version`. If it prints a version, run `pulseczar auth status`: exit code 0 means already signed in, so skip to step 5; exit code 4 means go to step 3.

## 2. Install

Pick one:

- macOS or Linux with Homebrew: `brew install pulseczar-com/tap/pulseczar`
- macOS or Linux without Homebrew: `curl -fsSL https://pulseczar.com/install.sh | sh`. It installs to `~/.local/bin`; add that folder to `PATH` if the script says so.
- Go 1.26 or newer: `go install github.com/pulseczar-com/cli/cmd/pulseczar@latest`
- Any system, including Windows: download the archive for the system from [GitHub Releases](https://github.com/pulseczar-com/cli/releases) and put `pulseczar` (`pulseczar.exe` on Windows) on `PATH`. Windows gets a zip.

After a manual download on macOS, run `xattr -d com.apple.quarantine pulseczar` if macOS blocks the program.

## 3. Sign in

Run `pulseczar auth login` in the background, or in some other way that lets you read its stderr while it runs, and leave it running. When input is not a terminal, it prints an address and a code to stderr, then waits up to 10 minutes.

Stop and give the address and the code to the user. Ask them to open the address, sign in, type the code and approve. Never try to approve it yourself. Tell them which access to choose:

- **Read only**: for checking monitors and incidents.
- **Read and write**: only when monitors will change.

The command exits when the user approves.

## 4. Verify

```sh
pulseczar auth status
pulseczar status
```

## 5. Commands

Add `--json` when you parse the output: it prints the API body unchanged. Piped output without `--json` is a compact table.

| Command | What it does |
| --- | --- |
| `pulseczar status` | Whether the monitors are up, with the counts. |
| `pulseczar monitors list [--status up\|down\|stale\|paused\|new]` | List monitors. |
| `pulseczar monitors show <monitor>` | One monitor, with its recent incidents. A heartbeat's ping URL is `ping_url` in `--json`. |
| `pulseczar monitors create <url> [--name <name>] [--every 5m]` | Add a website monitor. |
| `pulseczar monitors create --heartbeat --name <name> --every 1d [--grace 1h]` | Add a cron job monitor. |
| `pulseczar monitors update <monitor> [--name <name>] [--every 1m] [--grace 10m] [--url <url>]` | Change a name, interval, grace (heartbeat only) or address (website only). Everything else stays. |
| `pulseczar monitors pause <monitor>` / `monitors resume <monitor>` | Stop a monitor, or start it again. |
| `pulseczar monitors snooze <monitor> [1h\|24h\|next\|forever]` | Hold alerts. `monitors unsnooze <monitor>` turns them back on. |
| `pulseczar incidents [--open] [--since 24h] [--monitor <monitor>] [--cursor <next_cursor>]` | Incidents, newest first, 25 to a page. |
| `pulseczar incidents show <id>` | One incident. |

`<monitor>` is an id, a name, or the start of a name. `pulseczar <command> --help` shows every flag.

`--status` cannot be used with `--json`; filter the JSON with jq, such as `pulseczar monitors list --json | jq '.monitors[] | select(.status == "down")'`.

## 6. Rules

- Never print, log or store the token. Run `pulseczar auth token` only when the user asks for a CI secret.
- Ask the user before you pause, resume, snooze, unsnooze, create or update a monitor.
- Changes need a Read and write sign-in. If a change fails with exit code 4, tell the user and stop.
- Heartbeat names are not unique. Run `pulseczar monitors list` before `monitors create --heartbeat`; a second create makes a second monitor.
- Exit codes: 0 ok, 1 error, 2 usage, 4 not signed in or not allowed. Errors go to stderr.

## 7. CI

The user signs in once on their own computer, then runs `pulseczar auth token` and stores the output as the CI secret `PULSECZAR_TOKEN`. The CLI uses that variable in place of a saved token. Choose Read only unless the job changes monitors.
