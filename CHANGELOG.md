# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.0] - 2026-06-05

### Added

- `remind status` (alias `doctor`): health check — scheduler installed/running,
  time of last check, sink config + notifier availability, and reminder counts.
- `remind snooze <id> <dur>` and TUI `s`: postpone a reminder (also clears
  done/paused). Duration accepts `10m`, `1h`, `2d`.
- `remind edit <id> [--msg|--when|--repeat]` and TUI `e` (edit message): change a
  reminder in place instead of delete + re-add.
- `remind disable <id>` / `enable <id>` and TUI `p`: pause a reminder — kept on
  record and listed, but never fires — then resume it.
- `remind check` now records the time it last ran (surfaced by `remind status`).

### Changed

- systemd timer is now `Persistent=true`, so runs missed while the machine was
  off are caught up on next boot (macOS launchd already catches up on wake).

## [0.1.0] - 2026-06-05

First public release.

### Added

- Interactive TUI (Bubble Tea) to browse, add, complete, and delete reminders;
  key bindings: `a`/`n` add, `x`/`enter`/`space` mark done, `r` cycle repeat
  pattern, `d` delete, `g`/`G` top/bottom, `?` help overlay, `q` quit.
- CLI sub-commands: `remind add "msg" "when" [--repeat ...]`, `ls`, `rm <id>`,
  `done <id>`, `check`, `test`.
- Natural-language time parsing: `in 30m` / `in 1h30m` / `in 2d`, `today 15:00`,
  `tomorrow 9am`, bare clock (`14:30`), weekday (`fri 18:00`), and absolute
  datetime (`2026-06-10 14:30`).
- Repeat patterns: named presets (`daily`, `weekdays`, `weekly`, `monthly`,
  `yearly`, `hourly`), arbitrary intervals (`every 2w`, `every 3d`, `every 6h`),
  and weekday sets (`mon,wed,fri`); stored in a canonical form.
- Native OS notifications: macOS via `osascript` or `terminal-notifier`, Linux
  via `notify-send`.
- ntfy phone push notifications; `remind ntfy setup` generates a secret topic,
  writes config, and prints a scannable terminal QR code; `remind ntfy` shows
  the current topic, URL, and QR.
- Configurable notification sinks: `remind sinks <local|ntfy|both>` (default `both`).
- Background scheduler installed by `remind install` — launchd agent on macOS,
  systemd `--user` timer on Linux — polling `remind check` every 60 s;
  `remind uninstall` removes it.
- Single-file atomic JSON storage; config via flags/env/file with documented
  precedence (**env > file > default**).
- Distribution: Homebrew cask, `install.sh`, and prebuilt binaries via GoReleaser
  for Linux and macOS on amd64 and arm64.

[Unreleased]: https://github.com/ianaya89/remind/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/ianaya89/remind/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/ianaya89/remind/releases/tag/v0.1.0
