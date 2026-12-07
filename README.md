<p align="center">
  <img src="docs/img/hero.png" alt="Ping the rubber duck" width="720">
</p>

# Ping: customizable notifications for Claude Code

**English** | [Português (BR)](README.pt-BR.md) | [Español](README.es.md)

> Community project, not affiliated with Anthropic. "Claude" and "Claude Code" are trademarks of Anthropic.

**Ping tells you when Claude Code needs you, and stays quiet when it doesn't.** Customize it in plain words: `/ping if the deploy fails, send it to my phone`.

<p align="center">
  <img src="docs/img/demo.gif" alt="Ping in action: a notice when Claude needs permission, one click back to the session, quiet when you are already looking, phone when you are away, rules in plain words, tray duck" width="720">
</p>

**Why Ping**

- **Customize it in plain words.** Rules, modes and quiet hours from one sentence. No config files.
- **Quiet when it should be.** Nothing when you are already looking, for short answers, in Do Not Disturb or presentations. Permission and errors always get through.
- **One click to the exact session.** VS Code, Windows Terminal, JetBrains, Git Bash, PowerShell.
- **Insists when you are away.** Again on screen, then on your phone (ntfy, set up with a QR code) or in Slack, Teams or Discord.
- **Small and private.** One program, no dependencies, no account, no telemetry. A tray duck shows what is waiting (Windows and Linux).

## What it is

Ping tells you when Claude Code needs you. You can work on something else and stop checking the tab every minute.

- **A notice on your screen** when Claude finishes, asks for permission, waits for your answer or stops with an error. It shows the project, the branch and how long it took. A button takes you back to the right window (VS Code, Windows Terminal, Git Bash, PowerShell, JetBrains...).
- **No noise**: no notice for very short answers or when you are already looking at the window. It respects Do Not Disturb, quiet hours and presentations.
- **Reminders**: a "Remind me in 10 min" button, a notice that insists if you do not answer, and your own reminders.
- **Phone and chat (optional)**: sends notices to your phone (ntfy app) or to Slack, Teams or Discord. Off until you set it up.
- **Rules in your own words**: `/ping if the deploy fails, send it to my phone`.
- **Panel**: `/ping` alone opens a panel with buttons.
- **Tray duck** (Windows and Linux): shows how many notices are waiting for you. On Windows, **Ctrl+Alt+P** jumps to the session that has waited longest.

One small program, about 100 ms per notice. No account, no telemetry.

## Install

You need Claude Code (terminal, VS Code, JetBrains or the desktop app).

1. Add the marketplace:

   ```
   /plugin marketplace add KaBrz23/claude-ping
   ```

2. Install the plugin. Choose the **user** scope, so Ping works in every project:

   ```
   /plugin install ping@claude-ping
   ```

3. Open a new Claude Code session (in VS Code: reload the window).

If `/ping` does not show up, your Claude Code version has no mod support: use `/ping:ping` instead, with the same words after it.

## First steps

1. `/ping test`: you see one notice of each type. If nothing shows, run `/ping doctor`.
2. `/ping`: opens the panel. Click a type to switch it between with sound, no sound and off.
3. `/ping mute 1h`: no sound for one hour (notices still show). `/ping unmute` undoes it.
4. `/ping help`: every command.

## Most useful commands

| Command | What it does |
|---|---|
| `/ping` | status and panel |
| `/ping test` | one notice of each type |
| `/ping mute <time>` / `unmute` | no sound for a while, e.g. `15m`, `1h`, `2h30m`, `until 6pm`, `until tomorrow` (09:00); a bare number is minutes |
| `/ping on` / `off` | turn every notice on / off |
| `/ping <type> on\|silent\|off` | one type with sound / no sound / off, e.g. `/ping done silent` |
| `/ping only here` / `all` | only the project you are in / back to everything |
| `/ping doctor` | why a notice did not show |
| `/ping phone` | set up notices on your phone ([how](#phone-setup)) |
| `/ping <any sentence>` | Claude turns it into a rule ([examples](#rules-and-modes)) |
| `/ping help` | every command |

## Notice types

| Type | When | Default |
|---|---|---|
| `done` | Claude finished answering | on |
| `permission` | Claude asks permission to use a tool | on |
| `waiting` | Claude is waiting for your answer | on |
| `error` | the answer stopped with an error (API error, usage limit...) | on |
| `subagent` | a subagent finished | off |
| `task` | a task was completed | off |
| `denied` | a tool was blocked | off |
| `connector` | an MCP connector asks you something | off |
| `compact` | the conversation is being summarized | off |

The Portuguese and Spanish names (`terminou`, `permissão`, `terminó`, `permiso`...) also work.

## All commands

**On, off and mute**

| Command | What it does |
|---|---|
| `/ping on` / `off` | turn every notice on / off |
| `/ping mute <time>` / `unmute` | no sound for a while; notices still show |
| `/ping once` | notify the next "done" of this session, even when muted |
| `/ping only here` | only notices from the project you are in |
| `/ping only <type>` / `all` | only one type / back to everything |
| `/ping mute project <name> [time]` / `mute this` | mute one project (default 8 h) / the project you are in |
| `/ping off project <name>` / `on project <name>` | turn one project off / back on |
| `/ping <type> on\|silent\|off` | per type: with sound, no sound, off |

**Filters (when not to notify)**

| Command | What it does |
|---|---|
| `/ping short <secs\|off>` | no "done" for answers shorter than that (default 30 seconds) |
| `/ping focus on\|off` | no notice when the Claude window is already in front (permission and error always notify) |
| `/ping dnd on\|off` | no sound while the system Do Not Disturb is on |
| `/ping presentation on\|off` | hold notices while you present or an app is in full screen, and show them after |
| `/ping burst on\|off` | several notices at the same time become one |
| `/ping delay permission <secs>` / `delay waiting <secs>` | wait a little before notifying; cancelled if you answer first (0 to 60) |
| `/ping quiet add --days weekdays --from 12:00 --to 13:00` | quiet hours. `--days daily\|weekdays\|weekend\|mon,tue`; `--only error,permission` keeps those types; `--off` hides notices instead of only muting |
| `/ping quiet list` / `quiet rm <n>` / `quiet clear` | list / delete one / delete all quiet hours |

**Reminders**

| Command | What it does |
|---|---|
| `/ping snooze <time>` | time of the "Remind me" button on the notice (default 10 min) |
| `/ping escalation on\|off` | insist when you do not answer: notice now, again at 5 min, phone at 15 min (permission, waiting and error) |
| `/ping escalation steps 0,5,15` | change those minutes |
| `/ping away <secs\|time>` | after this long without using the PC (or with the screen locked) you count as away, and the phone/webhook get the notices (default 3 min) |
| `/ping remind <time> <text>` / `reminders` / `reminders clear` | your own reminders, e.g. `/ping remind 30m review the PR` |

**Rules and modes**

| Command | What it does |
|---|---|
| `/ping rules` | list the rules |
| `/ping rule rm <id or words>` / `rule off <id>` / `rule on <id>` | delete / pause / resume a rule |
| `/ping rule add --type error --contains deploy --phone --text "..."` | a rule by hand. When: `--type`, `--project`, `--contains`, `--branch`, `--min 5m`. Then: `--phone`, `--webhook`, `--voice`, `--sound`, `--urgent`, `--mute`, `--silent`, `--force` (ignore filters) |
| `/ping mode list` / `mode <name>` / `mode off` / `mode rm <name>` | list / turn on / turn off / delete a mode |
| `/ping mode add meeting --types permission:silent` | a mode by hand: types left out do not notify while it is on; also `--sound`, `--phone` |

**Phone and webhook**

| Command | What it does |
|---|---|
| `/ping phone` | set up the phone ([steps](#phone-setup)) |
| `/ping phone test` / `off` | send a test / turn the phone off |
| `/ping phone show [--text]` | show the QR code again (`--text` prints it as text in the terminal) |
| `/ping phone reset` | new secret channel (use it if the old one leaked) |
| `/ping phone private on\|off` | hide the project name on the phone |
| `/ping phone details on\|off` | also send the start of the answer to the phone |
| `/ping phone server <url>` | use your own ntfy server instead of ntfy.sh |
| `/ping webhook <url>` / `webhook test` / `webhook off` | Slack, Teams, Discord or any URL that accepts JSON |
| `/ping webhook details on\|off` | also send the start of the answer to the webhook |

**Look and sound**

| Command | What it does |
|---|---|
| `/ping <type> sound <name\|file\|default\|none>` | sound of one type: a system sound, your own file, the default or none |
| `/ping sounds` | list and play the sounds |
| `/ping detail full\|short\|private` | what the notice shows ([details](#privacy)) |
| `/ping voice on\|off` | a short voice says "project done" (off by default) |
| `/ping voice list` / `voice test` / `voice auto` / `voice <name>` | see the voices on your computer / hear one / let Ping choose / choose one |
| `/ping tray on\|off` | Windows and Linux: the duck in the tray. Its badge counts the notices waiting for you; click to see them and open the session (on Linux, left click opens the session waiting longest); right click to mute for 1 hour or quit |
| `/ping tray hotkey <keys>` | Windows: the hotkey to the session that has waited longest (default `Ctrl+Alt+P`). Use Ctrl, Alt, Shift or Win plus a letter, digit or F1-F12, e.g. `Ctrl+Shift+F9` |
| `/ping lang pt-br\|en\|es\|auto` | language (auto = the system language) |
| `/ping reset` | back to defaults (phone, webhook and rules too) |

## Rules and modes

Write what you want after `/ping`, in English, Portuguese or Spanish. Claude turns it into a rule, a mode or quiet hours, runs it and shows what changed:

```
/ping if the deploy fails, send it to my phone
/ping weekends only errors
/ping create a "meeting" mode: only permission, no sound
/ping no notices from 12:00 to 13:00 on weekdays
```

`/ping rules` and `/ping mode list` show what you have. A mode is a set of settings with a name that you turn on and off (`/ping mode meeting`, `/ping mode off`).

## Phone setup

The phone uses [ntfy](https://ntfy.sh), a free app for push notices.

1. Install the **ntfy** app on your phone (Android or iPhone).
2. Run `/ping phone`. Ping creates a secret channel and opens a QR code image on your computer.
3. Point the phone **camera** at the QR code. On Android, the ntfy app opens already subscribed to your channel.
4. If it does not open (for example on iPhone): open ntfy, tap **+** and type the topic that `/ping phone` printed.
5. Ping sends a test notice. Did it arrive? You are done.

Notes:
- With no screen to show the image (SSH, WSL without `wslview`, Linux without a desktop), Ping prints the image path and the topic. `/ping phone show --text` prints the QR code as text.
- The phone does not get every notice. It gets one when you are away from the PC, when a notice has had no answer for 15 minutes, or when a rule says so.
- Anyone who knows the topic can read your notices. Do not share it. `/ping phone reset` makes a new one.

## Privacy

Nothing leaves your computer unless you turn on the phone or the webhook. There is no account and no telemetry.

When they are on, the phone and the webhook get only the notice type, the project name and the time. They get the start of the answer only if you turn on `/ping phone details on` or `/ping webhook details on`. The QR image is a local file and is deleted by `/ping phone off` and `/ping phone reset`.

`/ping detail` chooses how much a notice shows:

| Level | On your screen | Phone and webhook |
|---|---|---|
| `full` (default) | the start of Claude's answer | type, project, time |
| `short` | no answer text | type, project, time |
| `private` | no content at all: no answer text, error reason or subagent name | type and time, with "a session" instead of the project name |

The phone and webhook can only be set in your personal settings, never by a project folder.

## Platforms

Ping runs on Windows, macOS and Linux. It was tested by hand on Windows 11. Linux is tested in a real desktop session inside Docker (Xfce panel, dunst) on every change. macOS is checked on real Macs in GitHub Actions (presentation detection, notification command); the notice itself and clicking it are not yet tested by hand on a Mac.

| Feature | Windows | macOS | Linux |
|---|---|---|---|
| Notices, sounds, voice, reminders, rules, phone, webhook | yes | yes | yes (needs a notification service) |
| Buttons on the notice ("Open in...", "Remind me") | yes | no (clicking the notice opens the session if `terminal-notifier` is installed: `brew install terminal-notifier`; `/ping doctor` tells you) | if your notification service supports them |
| Do Not Disturb | yes (Windows 11) | yes, handled by macOS Focus (custom sound files and voice still play) | GNOME and KDE |
| Presentation / full screen | yes | yes (Keynote, PowerPoint, Zoom, Teams, FaceTime, video in the browser... via `pmset`) | yes (apps that keep the screen awake, or a full-screen window on X11; your own terminal in full screen does not count) |
| Tray duck | yes (plus the Ctrl+Alt+P hotkey) | no | yes on KDE, Xfce, Cinnamon, MATE, LXQt and waybar; GNOME needs the AppIndicator extension. No hotkey: left click opens the session waiting longest |

More details:
- **Windows** needs Git Bash (Claude Code already needs Git for Windows). Windows on ARM runs the x64 build. Ping tries to focus the exact tab; if it cannot, it focuses the window. Sharing your screen in a call app is detected only in full screen.
- **Linux**: for full-screen detection on X11, install `xprop` (package `x11-utils`); it is optional.
- **Linux** on Wayland: "Open in..." may not bring the window to the front.
- Without mod support there is no panel and no plain `/ping`: use `/ping:ping`, which answers through the model.

## Update and uninstall

Claude Code does not update plugins from community marketplaces on its own. Turn it on once: `/plugin` > **Marketplaces** > `claude-ping` > **Enable auto-update**. To update by hand: `/plugin marketplace update claude-ping`, then open a new session.

To uninstall: `/plugin uninstall ping@claude-ping` and `/plugin marketplace remove claude-ping`.

## License

[MIT](LICENSE). Contributions: [docs/CONTRIBUTING.md](docs/CONTRIBUTING.md). Changes in each version: [CHANGELOG.md](CHANGELOG.md).
