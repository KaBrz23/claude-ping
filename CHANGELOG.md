# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.1.5]

### Fixed
- Windows: Do Not Disturb was read from the wrong state (the first hour after installing Windows), so it never matched the real Do Not Disturb / Focus assist. It now reads the Windows 11 Do Not Disturb profile (off, priority only, alarms only) and `/ping doctor` shows the level.
- Privacy mode still sent the project name in the `project` field of the generic webhook JSON.
- Privacy mode showed the text of a custom Notification message in the notice; it now shows the generic text.
- Quiet hours that cross midnight with `--days` used the wrong day for the after-midnight part (`--days fri --from 22:00 --to 06:00` was also quiet on Friday early morning).
- `/ping mute 999999999d` overflowed and ended up "muted until" a time in the past; absurd durations are now refused.

### Changed
- `/ping:ping` and the sentence translator now know `burst`, `delay`, `away`, `snooze`, `escalation`, `tray`, `status` and `webhook details`; the mod also answers `silenciar`, `desmutar`, `language` and the Spanish words (`ayuda`, `regla`, `recordar`...) right away. A test checks that every word the mod sends straight to the binary is a real command.
- Docs: CONTRIBUTING rewritten (layout, test variables, how to add a command), README limitations say what `presentation` and `dnd` detect on Windows, the scope notes no longer promise screen-sharing detection.
- Voice sounds natural and no longer blocks the hook: it speaks from a detached process with short human sentences per notice type and language ("O projeto ddce frontend terminou.", "ddce frontend needs your permission."), the project name made speakable (kebab/snake/camel split, paths and symbols dropped).
- Windows uses the OneCore voices (`Windows.Media.SpeechSynthesis`) and falls back to the desktop SAPI; macOS `say` prefers Premium/Enhanced voices of the language; Linux uses `spd-say`/`espeak-ng` with the language voice, and `piper` when `CLAUDE_PING_PIPER_MODEL` points to a model. Everything stays local: cloud ("Online") voices are never used.

### Added
- `/ping voice list`, `/ping voice test`, `/ping voice <name>` and `/ping voice auto` to see, hear and choose the voice.

## [0.1.4]

### Fixed
- `/ping off project <name>` and `/ping on project <name>` turned every notice off/on instead of only that project.
- `/ping <type> sound <name>` was read as `<type> on` and did not change the sound.

### Changed
- `/ping help` lists every command, grouped, with a table of the notice types (a test fails if a command is missing).
- README: `/ping help`, `status`, `burst`, `delay`, `away`, `snippet`, `escalation on|off`, `on|off project`, `mode rm`, `phone show`, `webhook details`, `tray hotkey`, the options of `rule add`/`mode add`/`quiet add`, a table of notice types and how to turn on auto-update.
- The mod runs `burst`, `delay` and `<cmd> project ...` right away instead of sending them to the model.

## [0.1.3]

### Fixed
- `/ping <sentence>` did nothing: the mod now translates the sentence into short forms itself (one model call), runs them and shows the result, instead of handing it to `/ping:ping`.
- A sentence starting with a command word ("silencia tudo por 5 minutos") is no longer run as a short form.

## [0.1.2]

### Changed
- With the mod active, `/ping:ping` is hidden from the command menu (typing it in full still works), so only `/ping` shows up.

## [0.1.1]

### Added
- Mod: plain `/ping` answers short forms right away (no model round trip) and `/ping` alone opens a panel with buttons (on/off, mute, test, mode per type). Without mod support, `/ping:ping` keeps working.

### Changed
- Removed `/ping name` and `/ping icon`; added `status --json` (used by the panel).
- Windows: the toast AppID follows the sender name, so a renamed sender shows up right away.
- READMEs: "start here" section, grouped commands, rules and modes examples.

## [0.1.0]

Initial release.

### Added
- Single native Go binary that handles every Claude Code hook (no extra processes, notice in about 100 ms on the author's Windows 11 machine).
- Nine notification types: done, permission, waiting and error (on by default); subagent, task, denied, connector and compact (off by default).
- Notice content: project, git branch, duration and the start of the last answer (hidden in privacy mode), with a Ping the rubber duck pose and color per type.
- "Open in <app>" button (VS Code, Cursor, Windows Terminal, Git Bash, PowerShell, cmd, JetBrains...) that focuses the exact tab when possible (Windows Terminal via UI Automation) or else the window.
- Muting and scope: `on`, `off`, `mute <time>`, `unmute`, `once`, `only here`, `only <type>`, `all`, per-project (`mute project`, `off project`, `mute this`) and per-type (`<type> on|silent|off`) controls.
- Filters: short answer, focused window, system Do Not Disturb, quiet hours, and presentation mode (screen sharing / full screen) that holds notices.
- Noise reduction: short wait before "waiting" and "permission" that cancels if you answered, no "waiting" while a subagent runs, burst grouping, notices removed from the notification center when you return to the session.
- Reminders: snooze button, escalation ladder (0 / 5 / 15 min) and personal reminders (`/ping remind 30m review the PR`).
- Away detection (locked or idle PC) that sends the notice to the phone.
- Rules and named modes written in natural language (Portuguese, English, Spanish) that Claude turns into `/ping` commands; the binary applies them.
- Sounds per type (system sounds or your own file) and an optional short voice (off by default).
- Channels: native toast, Windows tray duck with counter and global hotkey (Ctrl+Alt+P), terminal OSC 9 (config option), phone push through ntfy (secret random topic, QR code, privacy defaults) and Slack/Teams/Discord webhook.
- Sender name on notices is "Claude Code", so you know where a notice came from.
- `/ping test` (one of each type) and `/ping doctor` (what is missing and why a notice did not show).
- Languages: Portuguese, English and Spanish.
- Windows, macOS (universal) and Linux (x86_64, aarch64) builds, CI on all three systems.
- Everything that leaves the machine is opt-in, configured only in the personal config (never in project config); secrets are masked; no telemetry.

[Unreleased]: https://github.com/KaBrz23/claude-ping/compare/v0.1.5...HEAD
[0.1.5]: https://github.com/KaBrz23/claude-ping/compare/v0.1.4...v0.1.5
[0.1.4]: https://github.com/KaBrz23/claude-ping/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/KaBrz23/claude-ping/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/KaBrz23/claude-ping/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/KaBrz23/claude-ping/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/KaBrz23/claude-ping/releases/tag/v0.1.0
