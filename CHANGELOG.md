# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.1.8] - 2026-12-07

### Added
- `mute`, `mute this`, `mute project`, `snooze` and `remind` accept clock times as well as durations: `until 6pm`, `até 18h`, `hasta las 18`, `18:30`, `until tomorrow` / `até amanhã` / `hasta mañana` (tomorrow 09:00), `tomorrow 8am`, `até o almoço`. The confirmation says the resulting time (for example "tomorrow 09:00") so you can change it.
- Free-text `/ping`: when the model has to ask something, the reply now ends with how to answer (`/ping <your full answer>`).

### Fixed
- Free-text `/ping` no longer asks "which project?" for "silencia esse projeto": "this/esse/este/aqui/here" now means the current project (`mute this 2h`, `off this`). It prefers sensible defaults over questions.
- Rule summaries show the channel names (phone, voice, screen) in Portuguese and Spanish.

## [0.1.7] - 2026-12-05

Windows was tested by hand. Linux is now tested in a real desktop session inside Docker. macOS is checked on real Macs in CI; the notice itself is not yet tested by hand on a Mac.

### Added
- Linux: the tray duck (works on KDE, Xfce, Cinnamon, MATE, LXQt and waybar; GNOME needs the AppIndicator extension). Left click opens the session that has waited longest.
- Linux: presentation detection. No notice while an app keeps the screen awake (video, calls) or a full-screen window is open on X11. `xprop` (package `x11-utils`) is optional and improves full-screen detection.
- macOS: presentation detection (Keynote, PowerPoint, Zoom, Teams, FaceTime, video in the browser...).
- macOS: Focus is respected. The sound now plays inside the notice, so macOS silences it in Focus.
- `/ping doctor` on macOS checks whether `terminal-notifier` is installed (needed to open the session by clicking the notice).
- Linux GUI tests in Docker (Xvfb, dunst, Xfce panel) and a `linux-gui` CI job.
- Real-macOS checks in CI (presentation via `pmset`, sound command).

### Changed
- The tray duck is on by default on Linux too, as on Windows.
- `/ping tray` help and the Platforms section of the README say what works on each system.

## [0.1.6] - 2026-12-04

Windows was tested by hand. macOS and Linux were covered by automated tests only (CI on the three systems).

### Added
- `/ping detail full|short|private` chooses how much a notice shows: `full` = the start of the answer (default), `short` = no answer text, `private` = no content, and the phone/webhook get "a session" instead of the project name. It also accepts the panel words (`completo`, `curto`/`corto`, `privado`) and `/ping detalhe` / `/ping detalle`. The panel has a button that switches the level.
- `/ping phone` opens the QR code as an image (`phone-qr.png`, a local file) in your image viewer. Point the phone camera at it: on Android the ntfy app opens already subscribed. The server and topic are always printed, so you can type them in the app (iPhone). Without a screen (SSH, WSL without `wslview`, Linux without a desktop) the image path and the topic are printed instead; `/ping phone show --text` prints the QR code as text. `phone off` and `phone reset` delete the image. `CLAUDE_PING_NOOPEN=1` never opens the viewer.
- The panel and the mod's messages follow `/ping lang` (pt-br, en, es).
- `/ping doctor` shows which rule decided a notice, and translates the reasons.
- `/ping away` also accepts times like `90s` or `3m`.

### Changed
- `/ping snippet on|off` and `/ping privacy on|off` were replaced by `/ping detail`. Your old settings move over by themselves: `"privacy": true` becomes `private`, `"snippet": false` becomes `short`.
- Clearer texts everywhere (help, README, panel, messages), the same words in the three languages. The type names show with accents (`permissão`); the old spelling still works.
- `/ping` (status) shows sentences instead of raw values: "Insistence on: notice now, again at 5 min, phone at 15 min" instead of `[0 5 15] min (true)`, and on/off instead of true/false. `/ping escalation` prints the same sentence.
- Rule and mode lists use translated type names and `≥ 5 min` instead of `≥ 5min 00s`. The per-type label for "no sound" is the same as in the panel (`sem som`, `no sound`, `sin sonido`).
- Help and README: one line for `mute <time>`, `snooze <time>` and `remind <time>` (any time like `15m`, `1h`, `2h30m`; a bare number is minutes); `/ping tray on|off` and `/ping tray hotkey <keys>` explained separately; `/ping status` is no longer listed (it is the same as `/ping`, and still works).
- An unknown type now lists the valid types.

### Fixed
- Wrong input is refused with the right format, instead of being ignored or saved as if it worked: `mute project|this <time>`, `snooze <time>`, `escalation steps` (nothing is saved unless every step is a number of minutes, like `0,5,15`), `escalation <word>`, `away`, `delay`, `tray hotkey` (a modifier plus a letter, digit or F1-F12; saved as e.g. `Ctrl+Shift+F9`), `tray <word>`, the phone/webhook on/off options, `mode add --types` (format `permission:silent,idle:off`) and `rule add --min`.
- `/ping mode rm <name>` said "deleted" for a mode that does not exist.
- Claude Code's internal subagents no longer cause a "subagent" notice.
- A type with sound "none" showed "with sound" in the status and the panel; it now shows "no sound".
- `/ping rules` printed an empty line for rules without text.
- The panel and the mod's replies stayed in Portuguese whatever the language; the panel Test button failed in other languages.
- The phone QR code could not be scanned in the VS Code panel (the text QR was distorted), and it opened a web page instead of the ntfy app.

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

[Unreleased]: https://github.com/KaBrz23/claude-ping/compare/v0.1.8...HEAD
[0.1.8]: https://github.com/KaBrz23/claude-ping/compare/v0.1.7...v0.1.8
[0.1.7]: https://github.com/KaBrz23/claude-ping/compare/v0.1.6...v0.1.7
[0.1.6]: https://github.com/KaBrz23/claude-ping/compare/v0.1.5...v0.1.6
[0.1.5]: https://github.com/KaBrz23/claude-ping/compare/v0.1.4...v0.1.5
[0.1.4]: https://github.com/KaBrz23/claude-ping/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/KaBrz23/claude-ping/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/KaBrz23/claude-ping/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/KaBrz23/claude-ping/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/KaBrz23/claude-ping/releases/tag/v0.1.0
