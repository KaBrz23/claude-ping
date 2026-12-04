<p align="center">
  <img src="docs/img/hero.png" alt="Ping the rubber duck" width="720">
</p>

# Ping: notifications for Claude Code

**English** | [Português (BR)](README.pt-BR.md) | [Español](README.es.md)

> **Community project. Not affiliated with, endorsed by or sponsored by Anthropic. "Claude" and "Claude Code" are trademarks of Anthropic; the mascot Ping the rubber duck is original artwork and no Anthropic logos are used.**

<p align="center">
  <img src="docs/img/ping-anim.gif" alt="Ping the duck in the tray" width="360">
</p>

Ping tells you when Claude Code needs you, so you can look away while it works. It shows a native notification when a session finishes, asks for permission, waits for input or fails. It can remind you, insist, send the notice to your phone when you walked away, and follow rules you write in plain language.

It is a plugin with one native binary (Go). It only notifies, reminds and mutes. It is not an assistant (see [Out of scope](#out-of-scope)).

## Install

You need Claude Code (terminal, VS Code, JetBrains or the desktop app). On Windows, Claude Code already requires Git for Windows, and Ping uses the same Git Bash.

1. In Claude Code, add the marketplace and install the plugin:

   ```
   /plugin marketplace add KaBrz23/claude-ping
   /plugin install ping@claude-ping
   ```

   When asked, choose the **user** scope so Ping works in every project.
2. Open a new Claude Code session (or reload the window in VS Code) so the hooks load.
3. Run `/ping:ping test`: you should see one notice of each type. If something does not show up, run `/ping:ping doctor`.

Claude Code puts the plugin name in front of plugin commands, so the command is `/ping:ping`. In the rest of this README, `/ping <something>` means `/ping:ping <something>`.

The repository and the marketplace are called `claude-ping`, but the plugin is named `ping` because the plugin validator reserves names that start with `claude-`. The compiled programs come from the `release` branch, which every version updates.

**Update:** `/plugin marketplace update claude-ping`, then open a new session.
**Uninstall:** `/plugin uninstall ping@claude-ping` and `/plugin marketplace remove claude-ping`.

## Notification types

| Type | Default | When |
|---|---|---|
| `done` | on (with sound) | Claude finished the answer |
| `permission` | on | Claude asks for permission |
| `waiting` | on | Claude is waiting for your input |
| `error` | on | the turn ended with an error |
| `subagent` | off | a subagent started or finished |
| `task` | off | a task was completed |
| `denied` | off | a permission was denied |
| `connector` | off | a connector (MCP) asks you something |
| `compact` | off | the context is being compacted |

Each notice shows the project, git branch, duration and the start of the last answer (not in privacy mode), with a duck pose and color per type. Permission and error notices stay on screen until you see them. The "Open in ..." button brings back the right app (VS Code, Cursor, Windows Terminal, Git Bash, PowerShell, cmd, JetBrains...) and focuses the exact tab when it can.

## Features

**Mute and scope**
- `/ping mute 30m`, `/ping unmute`, `/ping off`, `/ping on`.
- `/ping once`: notify only the next "done" of this project, even when muted.
- `/ping only here`, `/ping only error`, `/ping all`.
- Per project: `/ping mute project api 2h`, `/ping off project api`, `/ping mute this`.
- Per type: `/ping done silent`, `/ping subagent on`, `/ping error sound Mail`.

**Filters**
- Short answer (`/ping short 30`, in seconds), focused window (`/ping focus on`), system Do Not Disturb (`/ping dnd on`).
- Quiet hours: `/ping quiet add --days weekdays --from 12:00 --to 13:00`.
- Presentation mode (`/ping presentation on`): when you are sharing the screen or in full screen, notices are held and not shown.

**Less noise**
- A short wait before "waiting" and "permission", cancelled if you already answered.
- No "waiting" while a subagent is running.
- Bursts of notices are grouped into one.
- A notice disappears from the notification center when you come back to the session.

**Reminders**
- Snooze button on the notice (default 10 min, `/ping snooze 15m`).
- Escalation ladder: at 0 min the notice, at 5 min again with a stronger sound and the tray duck flashing, at 15 min the phone (`/ping escalation off`, `/ping escalation steps 0,5,15`).
- Personal reminders: `/ping remind 30m review the PR`, `/ping reminders`, `/ping reminders clear`.
- Away to phone: when the PC is locked or idle (`/ping away 180`), the notice goes to your phone.

**Rules and modes in natural language**

`/ping` takes a short form or a sentence in Portuguese, English or Spanish. Claude turns the sentence into commands, runs them and shows what changed (it asks when it is ambiguous). Claude only writes the rule through the binary; the binary applies it, so notices do not get slower. Examples:

- `/ping if the deploy fails, send it to my phone`
- `/ping mute everything from 12:00 to 13:00 every day`
- `/ping weekends only errors`
- `/ping create a mode deploy: only error and permission, loud sound, phone`, then `/ping mode deploy`
- `/ping remind me in 30 min to review the PR`
- `/ping delete the deploy rule`

`/ping rules` lists the rules, `/ping mode list` lists the modes.

**Sounds and voice**
- A sound per type (system sound or your own file): `/ping done sound Glass`, `/ping sounds` plays every sound with its name.
- Short voice ("project done"), **off by default**: `/ping voice on`. It says only the project and the type, never the answer.

## Channels

- **Toast**: native notification of the system.
- **Tray duck (Windows)**: a duck with a counter that animates while something waits; click lists the sessions. Global hotkey **Ctrl+Alt+P** jumps to the session that has waited the longest (`/ping tray`, `/ping tray hotkey Ctrl+Alt+P`, `/ping tray off`).
- **Terminal**: OSC 9 escape sequence, useful over SSH. Off by default; enable with `"terminal": true` in the personal `config.json`.
- **Phone (ntfy)**: `/ping phone` creates a random secret channel (20+ characters), prints a QR code in the terminal and sends a test push. Install the ntfy app (Android/iOS), scan the QR. Privacy defaults: only type, project and time go out, no answer snippet; sent only when you are away, on the escalation ladder or by a rule. Options: `/ping phone private on` (no project name), `/ping phone details on` (add the snippet), `/ping phone reset` (new channel, the old one stops receiving), `/ping phone server <url>` (your own ntfy server), `/ping phone off`, `/ping phone test`, `/ping phone show`. HTTPS only, 3 s limit, failures are silent. Anyone who knows the topic can read your notices: do not share it.
- **Webhook** for Slack, Teams or Discord: `/ping webhook <url>`, `/ping webhook test`, `/ping webhook off`. Same limits as the phone.

## Command cheat-sheet

| Command | What it does |
|---|---|
| `/ping` | status |
| `/ping help` | all short forms |
| `/ping on` / `off` | all notices on / off |
| `/ping mute 30m` / `unmute` | mute the sound for a while |
| `/ping once` | next "done" only |
| `/ping only here` / `only <type>` / `all` | limit by project / type |
| `/ping mute project <name> [time]` / `off project <name>` / `mute this` | per project |
| `/ping <type> on\|silent\|off` | per type |
| `/ping <type> sound <name\|file\|default\|none>` | sound per type |
| `/ping short <secs\|off>` | ignore short answers |
| `/ping focus on\|off` | skip when the window is in front |
| `/ping dnd on\|off` | respect system Do Not Disturb |
| `/ping presentation on\|off` | hold notices while presenting |
| `/ping quiet add\|list\|rm` | quiet hours |
| `/ping rule add ... --text "..."` / `rules` / `rule rm <id>` | rules |
| `/ping mode add <name> ...` / `mode <name>` / `mode off` / `mode list` | named modes |
| `/ping remind 30m <text>` / `reminders` | personal reminders |
| `/ping phone ...` / `webhook ...` | phone and webhook |
| `/ping tray ...` | tray and hotkey |
| `/ping voice on\|off`, `snippet on\|off`, `privacy on\|off` | voice, snippet, privacy mode |
| `/ping sounds` | play every sound |
| `/ping lang pt-br\|en\|es` | language |
| `/ping test [type]` | one notice of each type |
| `/ping doctor` | what is missing and why a notice did not show |
| `/ping reset` | back to defaults (phone and rules too) |

Types: `done`, `permission`, `waiting`, `error`, `subagent`, `task`, `denied`, `connector`, `compact`.

## Name customization

The sender shown on notices (the app name on Windows, macOS and Linux, and the title prefix on ntfy and webhooks) is **"Claude Code"** by default, so you know where a notice came from. The duck stays the icon of each notice and of the tray.

## Privacy and security

- Everything that leaves your machine is opt-in: phone (ntfy) and webhook. With neither configured, Ping makes no network connection at all.
- Those destinations can be set only in your personal config (`~/.claude/claude-ping/config.json`, or under `CLAUDE_CONFIG_DIR`), never in a project config (`.claude/claude-ping.json` in a repository can only change local filters, types and rules, never destinations or channels, and cannot point a sound at a file path).
- By default the phone and webhook get only the type, the project and the time. The answer snippet needs `details on`, and `phone private on` removes the project name. Privacy mode removes the snippet everywhere.
- Secrets (the ntfy topic and webhook URLs) are masked in `/ping` and `/ping doctor`.
- HTTPS only, 3 s timeout, failures are silent.
- No telemetry, no analytics, no accounts.
- The only state kept is what is pending (reminders, ladder, read notices) plus a small local log.

## Platforms and limitations

- **Windows**: Claude Code runs hooks through **Git Bash**, so it must be installed. Windows on ARM runs the amd64 build through emulation. The exact-tab focus is best effort (Windows Terminal via UI Automation); otherwise the window is focused. Presentation and screen-share detection uses the Windows user notification state, so it may miss some apps.
- **macOS**: universal binary. No action buttons, no Do Not Disturb detection and no presentation detection. The author did not run it on real macOS hardware at release time (it builds and is tested in CI only).
- **Linux**: x86_64 and aarch64. Needs a notification daemon that speaks D-Bus. On Wayland a program cannot focus other windows, so "Open in ..." may not bring the window forward.
- The tray duck and the global hotkey are Windows only in this release.

## Performance

Measured on the author's Windows 11 machine, from the hook start to the toast shown: about **100 ms**, against about 16 s for the earlier bash + PowerShell prototype. Creating a process alone costs about 55 ms on that machine, and Git Bash takes about 140 ms to start (outside Ping's control, and the hooks are async so Claude does not wait). One machine, not a benchmark suite: your numbers will differ.

## Out of scope

Ping will not: resume or summarize what Claude did, answer questions about the history, let you answer permission prompts from the notification, or add command aliases. Other agents than Claude Code may come later.

## Troubleshooting

- `/ping doctor`: shows what is missing and why a notice did not appear (muted, short answer, focused window, quiet hours, presentation hold...).
- `/ping test`: shows one notice of each type.
- Windows: check that Git for Windows (Git Bash) is installed.
- Linux: check that a notification daemon is running.

## Contributing

See [docs/CONTRIBUTING.md](docs/CONTRIBUTING.md). Releases are listed in [CHANGELOG.md](CHANGELOG.md).

## License

[MIT](LICENSE), Copyright (c) 2026 Kauê Braz (KaBrz23).
