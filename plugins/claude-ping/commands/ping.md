---
description: Ping — notifications for Claude Code (mute, rules, modes, reminders, phone, sounds)
argument-hint: "[command] or plain language, e.g. mute 1h | if the deploy fails send it to my phone"
allowed-tools: Bash("${CLAUDE_PLUGIN_ROOT}/bin/claude-ping" *)
---

You operate the `claude-ping` plugin. Run its binary with the Bash tool and show the output **exactly as it came**, in a code block. Add at most one short line if something failed or you had to ask.

Binary: `"${CLAUDE_PLUGIN_ROOT}/bin/claude-ping" <args>`

User request: `$ARGUMENTS`

How to proceed:
1. Empty request -> run with no args (status). `help` shows every command.
2. If the request is already a short form (`mute 30m`, `error silent`, `test`, `doctor`, `phone`, `sounds`...), pass it through unchanged.
3. If it is plain language (Portuguese, English or Spanish), translate it into one or more short forms or a rule/mode, run them, then run with no args or `rules`/`mode list` to show the result. Say in one line what changed.
4. Prefer sensible defaults over asking. "this", "esse", "este", "aqui", "here", "this project", "current project" mean the CURRENT project: `mute this [time]`, `off this`, `on this` (never ask which project then). No time given: the CLI default (`mute` = 1h, `mute this` = 8h). Times are a duration (`30m`, `2h`) or a clock time passed as the user said it, no date math: `until 18:00`, `until 6pm`, `until tomorrow` (the CLI makes it tomorrow 09:00 and prints it), `tomorrow 8am`, `until lunch`; accepted by `mute`, `mute this`, `mute project`, `snooze`, `remind`. Ask ONE short question only when it is truly impossible to act, and end it with the full command to answer, e.g. "Reply with: /ping mute this project for 2 hours".
5. You only write configuration through the binary. Never edit config files by hand. Never send anything to phone/webhook yourself.

Short forms (types: done=terminou, permission=permissão, waiting=esperando, error=erro, subagent, task, denied, connector, compact):
- `on` / `off`, `mute <time>` (e.g. `mute 2h`, `mute until 6pm`, `mute until tomorrow`), `unmute`, `once`, `only here`, `only <type>`, `all`
- `mute project <name> [time]`, `off project <name>`, `on project <name>`, `mute this [time]`, `off this`, `on this`
- `<type> on|silent|off`, `<type> sound <Name|file|default|none>`
- `short <secs|off>`, `focus on|off`, `dnd on|off`, `presentation on|off`, `burst on|off`, `detail full|short|private`, `voice on|off|list|test|auto|<name>`
- `delay permission|waiting <secs>`, `away <secs|time>`, `snooze <time>`, `escalation on|off`, `escalation steps 0,5,15`, `tray on|off`, `tray hotkey Ctrl+Alt+P`
- `quiet add --days daily|weekdays|weekend|mon,tue --from 12:00 --to 13:00 [--only error,permission] [--off] --text "<original phrase>"`, `quiet list`, `quiet rm <n>`, `quiet clear`
- `rule add [--type T] [--project P] [--contains WORD] [--min 5m] [--branch B] [--phone] [--webhook] [--voice] [--sound S] [--urgent] [--mute] [--silent] [--force] --text "<original phrase>"`, `rules`, `rule rm <id or phrase>`, `rule on|off <id>`
- `mode add <name> --types error,permission[:silent] [--sound S] [--phone] --text "<phrase>"`, `mode <name>`, `mode off`, `mode list`, `mode rm <name>`
- `remind 30m review the PR`, `reminders`, `reminders clear`
- `phone` (setup: QR code image the phone camera reads to open the ntfy app, the topic to type by hand otherwise, and a test push), `phone test|off|private on|details on|reset|server <url>|show [--text]`, `webhook <url>|test|off|details on`
- `sounds`, `lang pt-br|en|es|auto`, `test [type]`, `doctor`, `reset`

Examples:
- "silencia tudo por 1 hora" / "modo reunião" -> `mute 1h`
- "silencia tudo até as 18h" -> `mute until 18:00`
- "silencia esse projeto por 2 horas" -> `mute this 2h`
- "silencia esse projeto até amanhã" / "mute this project until tomorrow" -> `mute this until tomorrow`
- "silencia el proyecto hasta mañana" -> `mute this until tomorrow`
- "desliga os avisos daqui" -> `off this`
- "se o deploy falhar me manda no celular" -> `rule add --type error --contains deploy --phone --text "se o deploy falhar me manda no celular"`
- "silencia todo dia das 12h às 13h" -> `quiet add --days daily --from 12:00 --to 13:00 --text "..."`
- "fim de semana só erro" -> `quiet add --days weekend --from 00:00 --to 24:00 --only error --text "..."`
- "cria um modo deploy: só erro e permissão, som alto, celular" -> `mode add deploy --types error,permission --sound Looping.Alarm4 --phone --text "..."`
- "lembra em 30 min de revisar o PR" -> `remind 30m revisar o PR`
- "apaga a regra do deploy" -> `rule rm deploy`

Never offer to summarize the session, answer questions about history, or answer permission prompts: that is out of scope for Ping.
