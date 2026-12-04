<p align="center">
  <img src="docs/img/hero.png" alt="Ping the rubber duck" width="720">
</p>

# Ping: notifications for Claude Code

**English** | [Português (BR)](README.pt-BR.md) | [Español](README.es.md)

> Community project, not affiliated with Anthropic. "Claude" and "Claude Code" are trademarks of Anthropic.

<p align="center">
  <img src="docs/img/ping-anim.gif" alt="Ping the duck in the tray" width="360">
</p>

## What it does

Ping tells you when Claude Code needs you, so you can work on something else instead of checking the tab every minute.

- **Native notifications** when Claude finishes, asks for permission, waits for you or fails. Each one shows the project, branch and duration, and an "Open in ..." button that takes you back to the right window (VS Code, Windows Terminal, Git Bash, PowerShell, JetBrains...).
- **No noise**: skips short answers and the window you are already looking at, respects Do Not Disturb, quiet hours and screen sharing.
- **Reminders**: a "Remind me in 10 min" button, a notice that insists if you do not answer, and personal reminders.
- **Phone and webhook** (optional): sends to your phone (ntfy, set up with a QR code) or to Slack, Teams or Discord. Off by default; only the type, project and time leave your machine.
- **Rules in plain language**: `/ping if the deploy fails, send it to my phone` or `/ping weekends only errors`.
- **Tray duck** (Windows) with a counter, and **Ctrl+Alt+P** to jump to the session that has waited the longest.

One small native program (Go), about 100 ms per notice. No telemetry, no accounts.

## Install

You need Claude Code (terminal, VS Code, JetBrains or the desktop app).

1. In Claude Code:

   ```
   /plugin marketplace add KaBrz23/claude-ping
   /plugin install ping@claude-ping
   ```

   Choose the **user** scope so Ping works in every project.
2. Open a new Claude Code session (or reload the VS Code window).
3. Run `/ping:ping test` to see one notice of each type.

Claude Code puts the plugin name in front of its commands, so the command is `/ping:ping`. Below, `/ping <something>` means `/ping:ping <something>`.

**Update:** `/plugin marketplace update claude-ping`, then open a new session.
**Uninstall:** `/plugin uninstall ping@claude-ping` and `/plugin marketplace remove claude-ping`.

## Command cheat-sheet

| Command | What it does |
|---|---|
| `/ping` | status |
| `/ping help` | every short form |
| `/ping test [type]` | one notice of each type (or just one) |
| `/ping doctor` | what is missing and why a notice did not show |
| `/ping on` / `off` | all notices on / off |
| `/ping mute 30m` / `unmute` | mute for a while |
| `/ping once` | notify only the next "done", even when muted |
| `/ping only here` / `only <type>` / `all` | limit to this project / one type / back to all |
| `/ping mute project <name> [time]` / `off project <name>` | per project |
| `/ping <type> on\|silent\|off` | per type |
| `/ping <type> sound <name\|file\|default\|none>` / `sounds` | sound per type / play every sound |
| `/ping short <secs\|off>` | ignore answers shorter than that |
| `/ping focus on\|off` | skip when the Claude window is in front |
| `/ping dnd on\|off` / `presentation on\|off` | respect Do Not Disturb / hold notices while sharing the screen |
| `/ping quiet add --days weekdays --from 12:00 --to 13:00` / `quiet list` / `quiet rm <n>` | quiet hours |
| `/ping snooze 15m` | time of the "Remind me" button |
| `/ping escalation off` / `escalation steps 0,5,15` | notice again at 5 min, phone at 15 min |
| `/ping remind 30m <text>` / `reminders` / `reminders clear` | personal reminders |
| `/ping phone` | set up the phone: secret channel, QR code, test push (install the ntfy app first) |
| `/ping phone test\|off\|reset\|private on\|details on\|server <url>` | phone options |
| `/ping webhook <url>` / `webhook test\|off` | Slack, Teams or Discord |
| `/ping tray` / `tray off` | tray duck and hotkey (Windows) |
| `/ping voice on\|off` | short voice ("project done"), off by default |
| `/ping privacy on\|off` | hide the answer snippet everywhere |
| `/ping lang pt-br\|en\|es` | language |
| `/ping rules` / `rule rm <id>` | list / delete rules |
| `/ping mode list` / `mode <name>` / `mode off` | named modes |
| `/ping reset` | back to defaults (phone and rules too) |
| `/ping <any sentence>` | Claude turns it into a rule, mode or quiet hours and shows what changed |

Types: `done`, `permission`, `waiting`, `error` (on by default), `subagent`, `task`, `denied`, `connector`, `compact` (off by default).

Anyone who knows your phone channel can read your notices: do not share it, and use `/ping phone reset` if it leaks. Phone and webhook can only be set in your personal config, never by a project.

## Limitations

- **Windows**: needs Git Bash (Claude Code already requires Git for Windows). Windows on ARM runs the amd64 build through emulation. Focusing the exact tab is best effort; otherwise the window is focused. Screen-share detection may miss some apps.
- **macOS**: no action buttons, no Do Not Disturb or presentation detection. Not tested on real macOS hardware yet (built and tested in CI only).
- **Linux**: needs a notification daemon (D-Bus). On Wayland, "Open in ..." may not bring the window forward.
- The tray duck and the hotkey are Windows only.

## License

[MIT](LICENSE). Contributions: [docs/CONTRIBUTING.md](docs/CONTRIBUTING.md). Releases: [CHANGELOG.md](CHANGELOG.md).
