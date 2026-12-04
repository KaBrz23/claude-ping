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
- **Control panel**: `/ping` alone opens a panel with buttons to turn notices on/off, mute, test and switch each type.
- **Tray duck** (Windows) with a counter, and **Ctrl+Alt+P** to jump to the session that has waited the longest.

One small native program (Go), about 100 ms per notice. No telemetry, no accounts.

## Install

You need Claude Code (terminal, VS Code, JetBrains or the desktop app).

1. Add the marketplace:

   ```
   /plugin marketplace add KaBrz23/claude-ping
   ```

   Then install the plugin:

   ```
   /plugin install ping@claude-ping
   ```

   Choose the **user** scope so Ping works in every project.
2. Open a new Claude Code session (or reload the VS Code window).
3. Type `/ping test` to see one notice of each type.

`/ping` answers right away, without going through the model. On a Claude Code version without mod support, `/ping` does not show up: use `/ping:ping` instead (same arguments).

**Update:** `/plugin marketplace update claude-ping`, then open a new session.
**Uninstall:** `/plugin uninstall ping@claude-ping` and `/plugin marketplace remove claude-ping`.

## Start here

| Command | What it does |
|---|---|
| `/ping` | opens the panel and shows the status |
| `/ping test` | one notice of each type |
| `/ping mute 1h` | quiet for an hour (`/ping unmute` to undo) |
| `/ping doctor` | why a notice did not show |
| `/ping <any sentence>` | Claude turns it into a rule (see [Rules and modes](#rules-and-modes)) |

## Command cheat-sheet

**On, off and mute**

| Command | What it does |
|---|---|
| `/ping on` / `off` | all notices on / off |
| `/ping mute 30m` / `unmute` | mute for a while |
| `/ping once` | notify only the next "done", even when muted |
| `/ping only here` | only notices from the project you are in now |
| `/ping only <type>` / `all` | only one type / back to every type |
| `/ping mute project <name> [time]` / `off project <name>` | mute or turn off one project |
| `/ping <type> on\|silent\|off` | per type: with sound, without sound, off |

**Filters**

| Command | What it does |
|---|---|
| `/ping short <secs\|off>` | ignore answers shorter than that |
| `/ping focus on\|off` | skip when the Claude window is in front |
| `/ping dnd on\|off` | respect the system Do Not Disturb |
| `/ping presentation on\|off` | hold notices while you share the screen |
| `/ping quiet add --days weekdays --from 12:00 --to 13:00` / `quiet list` / `quiet rm <n>` | quiet hours |

**Reminders**

| Command | What it does |
|---|---|
| `/ping snooze 15m` | time of the "Remind me" button |
| `/ping escalation off` | stop insisting when you do not answer |
| `/ping escalation steps 0,5,15` | when to insist: notice now, again at 5 min, phone at 15 min |
| `/ping remind 30m <text>` / `reminders` / `reminders clear` | personal reminders |

**Phone and webhook**

| Command | What it does |
|---|---|
| `/ping phone` | set up the phone: secret channel, QR code, test push (install the ntfy app first) |
| `/ping phone test` / `off` | test push / turn the phone off |
| `/ping phone reset` | new secret channel (use it if the old one leaked) |
| `/ping phone private on` | phone notices without the project name |
| `/ping phone details on` | phone also gets the start of the answer |
| `/ping phone server <url>` | use your own ntfy server instead of ntfy.sh |
| `/ping webhook <url>` / `webhook test\|off` | Slack, Teams or Discord |

**Look and sound**

| Command | What it does |
|---|---|
| `/ping <type> sound <name\|file\|default\|none>` / `sounds` | sound per type / play every sound |
| `/ping voice on\|off` | short voice ("project done"), off by default |
| `/ping privacy on\|off` | hide the answer snippet everywhere |
| `/ping tray` / `tray off` | tray duck and hotkey (Windows) |
| `/ping lang pt-br\|en\|es` | language |
| `/ping reset` | back to defaults (phone and rules too) |

Types: `done`, `permission`, `waiting`, `error` (on by default), `subagent`, `task`, `denied`, `connector`, `compact` (off by default).

## Rules and modes

Anything that is not a short form goes to Claude, which turns it into a rule, a named mode or quiet hours, and shows what changed:

```
/ping if the deploy fails, send it to my phone
/ping weekends only errors
/ping create a "meeting" mode: only permission, no sound
/ping no notices from 12:00 to 13:00 on weekdays
```

Then: `/ping rules` lists rules, `/ping rule rm <id>` deletes one, `/ping mode meeting` turns a mode on, `/ping mode off` turns it off, `/ping mode list` shows them all.

Anyone who knows your phone channel can read your notices: do not share it, and use `/ping phone reset` if it leaks. Phone and webhook can only be set in your personal config, never by a project.

## Limitations

- **Windows**: needs Git Bash (Claude Code already requires Git for Windows). Windows on ARM runs the amd64 build through emulation. Focusing the exact tab is best effort; otherwise the window is focused. Screen-share detection may miss some apps.
- **macOS**: no action buttons, no Do Not Disturb or presentation detection. Not tested on real macOS hardware yet (built and tested in CI only).
- **Linux**: needs a notification daemon (D-Bus). On Wayland, "Open in ..." may not bring the window forward.
- The tray duck and the hotkey are Windows only.
- Without mod support there is no panel and no plain `/ping`: use `/ping:ping`, which answers through the model.

## License

[MIT](LICENSE). Contributions: [docs/CONTRIBUTING.md](docs/CONTRIBUTING.md). Releases: [CHANGELOG.md](CHANGELOG.md).
