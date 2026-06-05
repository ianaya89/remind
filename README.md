# remind

[![CI](https://github.com/ianaya89/remind/actions/workflows/ci.yml/badge.svg)](https://github.com/ianaya89/remind/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/ianaya89/remind?sort=semver)](https://github.com/ianaya89/remind/releases)
![Go](https://img.shields.io/github/go-mod/go-version/ianaya89/remind)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A terminal reminders tool: interactive TUI to manage reminders, plus a CLI for scripting. Fires native OS notifications (macOS + Linux) and optional push to your phone via [ntfy](https://ntfy.sh). Built with Go + [Bubble Tea](https://github.com/charmbracelet/bubbletea).

Reminders are stored in a single JSON file on disk. A background scheduler (`launchd` on macOS, `systemd --user` on Linux) runs `remind check` every 60 seconds — run `remind install` once to set it up.

**Features:** interactive TUI · CLI add/list/rm/done/snooze/edit · OS notifications (osascript / terminal-notifier / notify-send) · ntfy phone push · repeating reminders (hourly/daily/weekly/weekdays/monthly/yearly + arbitrary intervals + weekday sets) · pause/resume · natural-language time parsing · atomic JSON storage · health-check (`remind status`).

## Quick start

```sh
# 1. install the binary (pick one method below)
brew install ianaya89/tap/remind

# 2. register the background scheduler
remind install

# 3. (optional) set up phone push: generates a random topic and prints a QR code
remind ntfy setup

# 4. add your first reminder
remind add "stand up" "in 30m"
remind add "weekly review" "fri 16:00" --repeat weekly
remind add "pay rent" "1st of every month 9:00" --repeat monthly
remind add "gym" "mon 7:00" --repeat mon,wed,fri

# 5. open the TUI
remind
```

## Installation

| Platform | Recommended |
| --- | --- |
| macOS | Homebrew or install script |
| Linux | install script or prebuilt binary |
| Any (with Go) | from source |

### Homebrew (macOS)

```sh
brew install ianaya89/tap/remind
```

> This is a Homebrew cask. macOS may quarantine the binary on first run — the cask strips the quarantine attribute automatically.

### Install script (Linux / macOS)

```sh
curl -fsSL https://raw.githubusercontent.com/ianaya89/remind/main/install.sh | sh
```

Installs to `~/.local/bin` by default.

### Prebuilt binary

Grab the tarball for your OS/arch from the [releases page](https://github.com/ianaya89/remind/releases):

```sh
tar -xzf remind_*_linux_amd64.tar.gz
install -m 0755 remind ~/.local/bin/remind
```

### From source (requires Go 1.26+)

```sh
git clone https://github.com/ianaya89/remind
cd remind
make install          # builds with version info into ~/.local/bin/remind
# or: go build -o ~/.local/bin/remind .
```

Ensure `~/.local/bin` is on your `PATH`.

### Scheduler setup

After installing the binary, register the background checker once:

```sh
remind install      # launchd agent (macOS) or systemd --user timer (Linux)
```

This writes and loads a per-user job that runs `remind check` every 60 seconds, surviving logout and reboot. To remove it:

```sh
remind uninstall
```

If reminders aren't firing, run `remind status` — it shows whether the scheduler is installed and running, when it last checked, and warns if something looks wrong.

## Usage

```sh
remind                              # open the TUI
remind add "msg" "when"             # add a reminder
remind add "msg" "when" --repeat daily
remind add "msg" "when" --repeat "every 2w"
remind add "msg" "when" --repeat mon,wed,fri
remind ls                           # list all reminders
remind rm <id>                      # delete a reminder
remind done <id>                    # mark done
remind snooze <id> <dur>            # postpone by a duration (e.g. 10m, 1h, 2d)
remind edit <id> [--msg "..."] [--when "..."] [--repeat ...]  # change a reminder in place
remind disable <id>                 # pause — kept on record, never fires
remind enable <id>                  # resume a paused reminder
remind status                       # health check: scheduler, last run, sinks, counts
remind check                        # fire due reminders (invoked by the scheduler)
remind install                      # set up the background scheduler
remind uninstall                    # remove it
remind ntfy setup [--force]         # generate a random ntfy topic, save to config, print QR
remind ntfy                         # show current ntfy topic, URL, and QR code
remind sinks [local|ntfy|both]      # show or set where notifications go (default: both)
remind test [msg]                   # send a test notification through all sinks
remind --version
```

### Reminder states

| State | List marker | Fires? | Notes |
| --- | --- | --- | --- |
| Pending / active | `[ ]` | Yes | Due time shown in green (or red if overdue) |
| Overdue | `[ ]` | On next `check` | Due time highlighted in red |
| Paused | `[~]` | No | Kept on record; shows "paused" instead of a due time |
| Done | `[x]` | No | One-shots land here after firing; recurring reminders advance instead |

List ordering: active/pending reminders first (soonest due first), then paused, then done.

### Managing reminders

**`remind snooze <id> <dur>`** — postpone a reminder to `now + dur`. Also clears the done and paused flags, so it works as a quick un-complete or un-pause.

```sh
remind snooze 3 10m     # push reminder #3 out by 10 minutes
remind snooze 7 2d      # push out by 2 days
```

Duration units: `m` (minutes), `h` (hours), `d` (days).

**`remind edit <id> [--msg "..."] [--when "..."] [--repeat ...]`** — change one or more fields of an existing reminder without deleting and re-adding it. All flags are optional, but at least one is required.

```sh
remind edit 4 --msg "daily standup"
remind edit 4 --when "tomorrow 9am"
remind edit 4 --when "fri 16:00" --repeat weekly
```

**`remind disable <id>` / `remind enable <id>`** — pause or resume a reminder. A paused reminder is kept on record and shown in `remind ls` with `[~]` and "paused" as its time, but it never fires. Aliases: `pause` / `resume`.

```sh
remind disable 2    # pause reminder #2
remind enable 2     # resume it
```

**`remind status`** (alias `doctor`) — health check. Prints whether the background scheduler is installed and running, when `remind check` last ran, the active sink config and whether the native notifier is available, and reminder counts (pending / overdue / paused / done). Warns if the scheduler is missing or appears stalled.

```sh
remind status
```

Example output:

```
remind v0.3.0

Scheduler:
  ✓ installed   ~/Library/LaunchAgents/com.ianaya89.remind.plist
  ✓ running
  last check  2026-06-05 14:02 (58s ago)

Notifications:
  sinks  both
  ✓ local  terminal-notifier
  ✓ ntfy   https://ntfy.sh/my-secret-topic

Reminders: 3 pending (1 overdue) · 1 paused · 5 done
```

### Time expressions

| Expression | Meaning |
| --- | --- |
| `in 30m` | 30 minutes from now |
| `in 1h30m` | 1 h 30 m from now |
| `in 2d` | 2 days from now |
| `today 15:00` | today at 15:00 |
| `tomorrow 9am` | tomorrow at 09:00 |
| `tomorrow` | tomorrow at 09:00 (default) |
| `15:00` / `9am` | today at that time, or tomorrow if already past |
| `fri 18:00` / `monday` | next occurrence of that weekday (defaults 09:00) |
| `2026-06-10 14:30` | absolute date and time |

### Repeat values

| Value | Meaning |
| --- | --- |
| _(omitted)_ / `none` | One-shot — marked done after firing |
| `hourly` | Every 1 hour |
| `daily` | Every 1 day |
| `weekly` | Every 7 days |
| `weekdays` | Monday–Friday (Mon, Tue, Wed, Thu, Fri) |
| `monthly` | Every calendar month (`AddDate(0,1,0)`) |
| `yearly` / `annually` | Every calendar year |
| `every Nw` / `every Nd` / `every Nh` / `every Nmo` / `every Nm` | Arbitrary interval — `N` periods of weeks, days, hours, months, or minutes |
| `mon,wed,fri` / `sat+sun` / `mon fri` | Fire on a specific set of weekdays (comma, `+`, or space separated) |

**Interval shorthand:** the `every` prefix is optional for bare intervals — `2w` is the same as `every 2w`. Spelled-out units work too: `every 3 days`. Count defaults to 1 if omitted (e.g. `w` → `every 1w` → `weekly`). Accepted unit aliases:

| Units | Canonical |
| --- | --- |
| `m`, `min`, `minute`, `minutes` | `m` (minute) |
| `h`, `hr`, `hrs`, `hour`, `hours` | `h` |
| `d`, `day`, `days` | `d` |
| `w`, `wk`, `wks`, `week`, `weeks` | `w` |
| `mo`, `month`, `months` | `mo` |
| `y`, `yr`, `yrs`, `year`, `years` | `y` |

**Canonical storage:** values are normalised before saving — `2w` → `every 2w`, `every 1d` → `daily`, `annually` → `yearly`, weekday sets are sorted into weekday order (`fri,mon` → `mon,fri`), and `mon,tue,wed,thu,fri` collapses to `weekdays`.

**Firing behaviour:** one-shot reminders are marked done after firing. Recurring reminders advance to the next occurrence automatically, skipping any missed slots when the scheduler catches up. `monthly` uses Go's `AddDate(0,1,0)` — e.g. Jan 31 + monthly lands in early March in a non-leap year.

**TUI vs CLI:** the `r` key in the TUI cycles a preset subset — `none`, `daily`, `weekdays`, `weekly`, `every 2w`, `monthly`, `yearly`. Arbitrary intervals and custom weekday sets must be set via `--repeat` in the CLI.

## TUI keybindings

| Key | Action |
| --- | --- |
| `j` / `k` or `↑` / `↓` | Move up / down |
| `a` / `n` | Add reminder (two prompts: message, then when) |
| `x` / `enter` / `space` | Toggle done |
| `s` | Snooze — prompts for a duration (`10m`, `1h`, `2d`); un-completes and un-pauses |
| `e` | Edit the selected reminder's message in place |
| `p` | Pause / resume (toggles disabled state) |
| `r` | Cycle repeat (none → daily → weekdays → weekly → every 2w → monthly → yearly) |
| `d` | Delete (asks to confirm) |
| `g` / `G` | Jump to top / bottom |
| `?` | Help overlay |
| `q` / `esc` | Quit |

## Notifications

Notifications are routed through one or more _sinks_. The active sink is controlled by the `sinks` config key (or `REMIND_SINKS` env var):

| Sink | Behaviour |
| --- | --- |
| `both` | OS banner **and** ntfy phone push (default) |
| `local` | Native OS banner only |
| `ntfy` | Phone push only (no local banner) |

Show or change the current mode at any time:

```sh
remind sinks            # print current mode
remind sinks local      # OS banner only
remind sinks ntfy       # phone push only
remind sinks both       # both (default)
```

Local OS banners are delivered via:

- **macOS** — `terminal-notifier` if installed, otherwise `osascript`
- **Linux** — `notify-send` (requires `libnotify`)

### Phone push via ntfy

The recommended setup:

```sh
remind ntfy setup
```

This generates a random 27-character topic name, writes it to your config file, and prints a terminal QR code. Then:

1. Install the [ntfy app](https://ntfy.sh) on your phone (iOS / Android / desktop).
2. Scan the QR code or add the printed URL to subscribe to the topic.
3. Run `remind test` to confirm notifications reach your phone.

The topic name is the secret — ntfy topics are public to anyone who knows the name, so `remind ntfy setup` generates a hard-to-guess random one. If a topic is already configured, re-run with `--force` to replace it.

To check your current topic, URL, and QR code at any time:

```sh
remind ntfy
```

**Alternative (manual config):** set `ntfy_topic` in your config file or via `REMIND_NTFY_TOPIC` directly. See the [Configuration](#configuration) section.

When `sinks = both`, the two channels run independently — one failing doesn't silence the other.

## Configuration

Precedence: **env var > config file > default**.

Config file location: `$REMIND_CONFIG`, or `$XDG_CONFIG_HOME/remind/config.toml` (default `~/.config/remind/config.toml`). A commented template is at [`config.example.toml`](config.example.toml).

| Config key | Env var | Default | Description |
| --- | --- | --- | --- |
| `dir` | `REMIND_DIR` | `$XDG_DATA_HOME/remind` or `~/.local/share/remind` | Where `reminders.json` is stored. |
| `ntfy_server` | `REMIND_NTFY_SERVER` | `https://ntfy.sh` | ntfy server URL. |
| `ntfy_topic` | `REMIND_NTFY_TOPIC` | _(empty, disabled)_ | ntfy topic for phone push. |
| `sinks` | `REMIND_SINKS` | `both` | Where notifications go: `local` \| `ntfy` \| `both`. |
| — | `REMIND_CONFIG` | see above | Override the config file path. |

### Config file

```toml
# ~/.config/remind/config.toml
dir = "~/.local/share/remind"
ntfy_server = "https://ntfy.sh"
ntfy_topic  = "change-me-to-something-secret"
sinks = "both"   # local | ntfy | both
```

## Storage

All reminders are kept in a single `reminders.json` file written atomically. The file lives under `$REMIND_DIR`, `$XDG_DATA_HOME/remind`, or `~/.local/share/remind` — whichever resolves first.

## Layout

```
remind/
├── cli.go          # main(); all CLI subcommands
├── model.go        # Bubble Tea model + key handlers
├── view.go         # TUI rendering (list, overlays, help)
├── reminder.go     # Reminder type, repeat logic, sorting, time formatting
├── timeparse.go    # natural-language time parser
├── notify.go       # OS and ntfy notification sinks
├── schedule.go     # launchd / systemd scheduler install/uninstall
├── config.go       # env/file/default config resolution
├── store.go        # JSON storage with atomic writes
├── *_test.go
└── go.mod
```

## Development

```sh
make build      # build ./remind with version stamped from git
make install    # build into $PREFIX/bin (default ~/.local)
make test       # go test ./...
make check      # fmt + vet + test
```

### Releasing

Tag and push; the release workflow runs [GoReleaser](https://goreleaser.com) to build cross-platform binaries, publish a GitHub release, and update the Homebrew cask in [`ianaya89/homebrew-tap`](https://github.com/ianaya89/homebrew-tap):

```sh
git tag v0.1.0
git push origin v0.1.0
```

## License

MIT
