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
- **No noise**: skips short answers and the window you are already looking at, respects Do Not Disturb, quiet hours and presentations.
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
3. Type `/ping test` to see one notice of each type, and `/ping help` for every command.

`/ping` answers right away, without going through the model. On a Claude Code version without mod support, `/ping` does not show up: use `/ping:ping` instead (same arguments).

**Updates:** Claude Code does not update plugins from community marketplaces on its own. Turn it on once: `/plugin` > **Marketplaces** > `claude-ping` > **Enable auto-update**. To update by hand: `/plugin marketplace update claude-ping`, then open a new session.
**Uninstall:** `/plugin uninstall ping@claude-ping` and `/plugin marketplace remove claude-ping`.

## Start here

| Command | What it does |
|---|---|
| `/ping` | opens the panel and shows the status |
| `/ping help` | every command, grouped |
| `/ping test` | one notice of each type |
| `/ping mute 1h` | quiet for an hour (`/ping unmute` to undo) |
| `/ping doctor` | why a notice did not show |
| `/ping <any sentence>` | Claude turns it into a rule (see [Rules and modes](#rules-and-modes)) |

## Notice types

| Type | When | Default |
|---|---|---|
| `done` | Claude finished answering | on |
| `permission` | Claude asks permission to use a tool | on |
| `waiting` | Claude is waiting for your answer | on |
| `error` | the turn failed (API error, usage limit...) | on |
| `subagent` | a subagent finished | off |
| `task` | a task was completed | off |
| `denied` | a tool call was denied | off |
| `connector` | an MCP connector asks you something | off |
| `compact` | the conversation is being compacted | off |

Turn one on or off with `/ping <type> on|silent|off` (silent = shows without sound).

## Command cheat-sheet

**On, off and mute**

| Command | What it does |
|---|---|
| `/ping on` / `off` | all notices on / off |
| `/ping status` | current state of everything (same as `/ping` in a terminal) |
| `/ping mute 30m` / `unmute` | mute for a while: notices still show, without sound |
| `/ping once` | notify only the next "done" of this session, even when muted |
| `/ping only here` | only notices from the project you are in now |
| `/ping only <type>` / `all` | only one type / back to every type |
| `/ping mute project <name> [time]` / `mute this` | mute one project (default 8 h) / the current one |
| `/ping off project <name>` / `on project <name>` | turn one project off / back on |
| `/ping <type> on\|silent\|off` | per type: with sound, without sound, off |

**Filters**

| Command | What it does |
|---|---|
| `/ping short <secs\|off>` | ignore answers shorter than that (default 30 s) |
| `/ping focus on\|off` | skip when the Claude window is already in front (permission and error still notify) |
| `/ping dnd on\|off` | no sound while the system Do Not Disturb is on |
| `/ping presentation on\|off` | hold notices while you present or an app is in full screen, and show them afterwards |
| `/ping burst on\|off` | several notices at once become one |
| `/ping delay permission <secs>` / `delay waiting <secs>` | wait before notifying; cancelled if you answer first |
| `/ping quiet add --days weekdays --from 12:00 --to 13:00` | quiet hours; `--days daily\|weekdays\|weekend\|mon,tue`, `--only error,permission` keeps those, `--off` hides instead of silencing |
| `/ping quiet list` / `quiet rm <n>` | list / delete quiet hours |

**Reminders**

| Command | What it does |
|---|---|
| `/ping snooze 15m` | time of the "Remind me" button |
| `/ping escalation on\|off` | insist when you do not answer |
| `/ping escalation steps 0,5,15` | when to insist: notice now, again at 5 min, phone at 15 min |
| `/ping away <secs>` | idle or locked this long counts as away: phone and webhook get the notice |
| `/ping remind 30m <text>` / `reminders` / `reminders clear` | personal reminders |

**Rules and modes**

| Command | What it does |
|---|---|
| `/ping rules` / `rule rm <id>` | list / delete rules |
| `/ping rule add --type error --contains deploy --phone --text "..."` | a rule by hand; also `--project`, `--branch`, `--min 5m`, `--webhook`, `--voice`, `--sound`, `--urgent`, `--mute`, `--silent`, `--force` |
| `/ping mode list` / `mode <name>` / `mode off` / `mode rm <name>` | named modes |
| `/ping mode add meeting --types permission:silent` | a mode by hand; also `--sound`, `--phone` |

**Phone and webhook**

| Command | What it does |
|---|---|
| `/ping phone` | set up the phone: secret channel, QR code, test push (install the ntfy app first) |
| `/ping phone test` / `off` / `show` | test push / turn the phone off / show the QR code again |
| `/ping phone reset` | new secret channel (use it if the old one leaked) |
| `/ping phone private on` | phone notices without the project name |
| `/ping phone details on` | phone also gets the start of the answer |
| `/ping phone server <url>` | use your own ntfy server instead of ntfy.sh |
| `/ping webhook <url>` / `webhook test\|off` | Slack, Teams or Discord |
| `/ping webhook details on` | the webhook also gets the start of the answer |

**Look and sound**

| Command | What it does |
|---|---|
| `/ping <type> sound <name\|file\|default\|none>` / `sounds` | sound per type / play every sound |
| `/ping voice on\|off` | short voice ("project done"), off by default |
| `/ping voice list\|test\|auto\|<name>` | list the local voices, hear a sample, automatic pick, choose one (offline, no cloud voices) |
| `/ping privacy on\|off` | hide the answer snippet everywhere |
| `/ping snippet on\|off` | show the start of the answer in the notice |
| `/ping tray on\|off` / `tray hotkey Ctrl+Alt+P` | tray duck / its hotkey (Windows) |
| `/ping lang pt-br\|en\|es` | language |
| `/ping reset` | back to defaults (phone and rules too) |

## Rules and modes

Anything that is not a short form goes to Claude, which turns it into a rule, a named mode or quiet hours, and shows what changed:

```
/ping if the deploy fails, send it to my phone
/ping weekends only errors
/ping create a "meeting" mode: only permission, no sound
/ping no notices from 12:00 to 13:00 on weekdays
```

Anyone who knows your phone channel can read your notices: do not share it, and use `/ping phone reset` if it leaks. Phone and webhook can only be set in your personal config, never by a project.

## Limitations

- **Windows**: needs Git Bash (Claude Code already requires Git for Windows). Windows on ARM runs the amd64 build through emulation. Focusing the exact tab is best effort; otherwise the window is focused. `presentation` detects full screen and the Windows presentation mode; sharing the screen in a call app without full screen is not detected yet. `dnd` reads the Windows 11 Do Not Disturb / Focus state (priority only and alarms only count as on); `/ping doctor` shows what Ping reads.
- **macOS**: no action buttons, no Do Not Disturb or presentation detection. Not tested on real macOS hardware yet (built and tested in CI only).
- **Linux**: needs a notification daemon (D-Bus). On Wayland, "Open in ..." may not bring the window forward.
- The tray duck and the hotkey are Windows only.
- Without mod support there is no panel and no plain `/ping`: use `/ping:ping`, which answers through the model.

## License

[MIT](LICENSE). Contributions: [docs/CONTRIBUTING.md](docs/CONTRIBUTING.md). Releases: [CHANGELOG.md](CHANGELOG.md).
