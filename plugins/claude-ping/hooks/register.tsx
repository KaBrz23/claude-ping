// Mod do Ping: /ping instantâneo (sem passar pelo modelo) e o painel com botões.
// Quem não tem suporte a mods continua com /ping:ping (commands/ping.md) e os hooks de hooks.json.
import { atom, read, update } from 'claude-code'
import type { Register } from 'claude-code'

import type { PingStatus, PingView } from '../types'

const PANE = 'ping'
const view = atom({ plugin: 'ping', key: 'view' } as const, {} as PingView, { shape: 'view-1' })

// Formas curtas que o binário entende: respondem na hora.
const SHORT = new Set([
  'on', 'off', 'liga', 'ligar', 'desliga', 'desligar', 'status', 'estado', 'mute', 'silencia', 'unmute',
  'once', 'only', 'all', 'test', 'testar', 'teste', 'doctor', 'sounds', 'sons', 'help', 'ajuda', 'rules',
  'regras', 'reminders', 'lembretes', 'quiet', 'mode', 'modo', 'short', 'focus', 'dnd', 'presentation',
  'detail', 'voice', 'lang', 'phone', 'webhook', 'tray', 'reset', 'remind', 'rule', 'snooze',
  'escalation', 'away', 'stop', 'done', 'terminou', 'permission', 'permissao', 'waiting', 'esperando',
  'error', 'erro', 'subagent', 'subagente', 'task', 'tarefa', 'denied', 'negada', 'connector', 'conector',
  'compact', 'compactando', 'burst', 'rajada', 'delay', 'atraso', 'project', 'projeto', 'escada', 'adiar',
  'foco', 'naoperturbe', 'apresentacao', 'voz', 'idioma', 'bandeja', 'celular',
  'lembra', 'lembrar', 'regra', 'horario', 'diagnostico', 'ausencia', 'curto',
  'silenciar', 'desmutar', 'language', 'lembrete', 'recordar', 'recuerda', 'regla', 'reglas', 'movil', 'ayuda',
  'permissão', 'terminó', 'permiso', 'tarea', 'denegado', 'detalhe', 'detalle',
])
// Comandos curtos que aceitam texto livre ou várias opções depois do verbo.
const LONG_FORMS = new Set(['remind', 'rule', 'quiet', 'mode', 'modo', 'webhook', 'phone', 'lang', 'test', 'testar', 'teste'])

// "mute this until tomorrow", "mute until 6pm": verbo + this/até + horário é forma curta (o binário entende).
const THIS_WORDS = new Set(['this', 'este', 'esta', 'aqui', 'here', 'until', 'ate', 'até', 'hasta'])

// Forma curta: começa com um verbo do ping e é curta (até 3 palavras), ou é um dos que aceitam texto/opções.
// "silencia tudo por 5 minutos" começa com verbo mas é frase: vai para o modelo traduzir.
function isShortForm(parts: string[]): boolean {
  const head = (parts[0] ?? '').toLowerCase()
  if (!SHORT.has(head)) return false
  if (parts.length <= 3) return true
  const second = (parts[1] ?? '').toLowerCase()
  return (
    LONG_FORMS.has(head) ||
    second === 'project' ||
    second === 'projeto' ||
    THIS_WORDS.has(second) ||
    parts.some(p => p.startsWith('--'))
  )
}

const NEXT_MODE: Record<string, string> = { on: 'silent', silent: 'off', off: 'on' }
const NEXT_DETAIL: Record<string, string> = { full: 'short', short: 'private', private: 'full' }

// Textos do painel e das respostas do mod: pt-br, en, es (mesma terminologia do CLI e dos READMEs).
// O idioma vem do `lang` do status --json (core.ResolveLang); desconhecido = inglês, como no CLI.
type Lang = 'pt-br' | 'en' | 'es'
const STR = {
  'pt-br': {
    notRun: 'O Ping não rodou', noAnswer: 'o Ping não respondeu', reading: 'Lendo o estado do Ping...', refresh: 'Atualizar',
    state: 'Estado', stateOff: 'desligado', stateOn: 'ligado', mutedUntil: 'silenciado até', mode: 'modo',
    turnOff: 'Desligar', turnOn: 'Ligar', unmute: 'Voltar o som', mute30: 'Silenciar 30 min', mute60: 'Silenciar 1 h', test: 'Testar',
    types: 'Tipos de aviso (clique para trocar: com som, sem som, desligado)',
    on: 'com som', silent: 'sem som', off: 'desligado',
    phone: 'Celular', voice: 'voz', rules: 'regras', phoneOn: 'ligado', phoneOff: 'desligado', voiceOn: 'ligada', voiceOff: 'desligada',
    detail: 'Detalhe', detailFull: 'completo', detailShort: 'curto', detailPrivate: 'privado',
    close: 'Fechar',
    description: 'Ping: avisos do Claude Code. Sozinho abre o painel; aceita um comando (veja /ping help) ou uma frase.',
    cantUnderstand: (reason: string) => `Ping: não consegui entender agora (${reason}). Tente de novo ou veja /ping help.`,
    badSentence: 'Ping: não entendi a frase. Tente de outro jeito ou use /ping help.',
    nothing: 'não achei nada para mudar. Veja /ping help.',
    replyHint: 'Responda com /ping <sua resposta completa>',
  },
  en: {
    notRun: 'Ping did not run', noAnswer: 'Ping did not answer', reading: 'Reading Ping status...', refresh: 'Refresh',
    state: 'State', stateOff: 'off', stateOn: 'on', mutedUntil: 'muted until', mode: 'mode',
    turnOff: 'Turn off', turnOn: 'Turn on', unmute: 'Unmute', mute30: 'Mute 30 min', mute60: 'Mute 1 h', test: 'Test',
    types: 'Notice types (click to switch: with sound, no sound, off)',
    on: 'with sound', silent: 'no sound', off: 'off',
    phone: 'Phone', voice: 'voice', rules: 'rules', phoneOn: 'on', phoneOff: 'off', voiceOn: 'on', voiceOff: 'off',
    detail: 'Detail', detailFull: 'full', detailShort: 'short', detailPrivate: 'private',
    close: 'Close',
    description: 'Ping: Claude Code notifications. Alone it opens the panel; accepts a command (see /ping help) or a sentence.',
    cantUnderstand: (reason: string) => `Ping: could not understand right now (${reason}). Try again or use /ping help.`,
    badSentence: 'Ping: I did not understand that sentence. Try another way or use /ping help.',
    nothing: 'found nothing to change. See /ping help.',
    replyHint: 'Reply with /ping <your full answer>',
  },
  es: {
    notRun: 'Ping no se ejecutó', noAnswer: 'Ping no respondió', reading: 'Leyendo el estado de Ping...', refresh: 'Actualizar',
    state: 'Estado', stateOff: 'apagado', stateOn: 'activado', mutedUntil: 'silenciado hasta', mode: 'modo',
    turnOff: 'Apagar', turnOn: 'Activar', unmute: 'Volver a sonar', mute30: 'Silenciar 30 min', mute60: 'Silenciar 1 h', test: 'Probar',
    types: 'Tipos de aviso (clic para cambiar: con sonido, sin sonido, apagado)',
    on: 'con sonido', silent: 'sin sonido', off: 'apagado',
    phone: 'Celular', voice: 'voz', rules: 'reglas', phoneOn: 'activado', phoneOff: 'apagado', voiceOn: 'activada', voiceOff: 'apagada',
    detail: 'Detalle', detailFull: 'completo', detailShort: 'corto', detailPrivate: 'privado',
    close: 'Cerrar',
    description: 'Ping: avisos de Claude Code. Solo abre el panel; acepta un comando (ver /ping help) o una frase.',
    cantUnderstand: (reason: string) => `Ping: no pude entender ahora (${reason}). Inténtalo de nuevo o usa /ping help.`,
    badSentence: 'Ping: no entendí la frase. Prueba de otro modo o usa /ping help.',
    nothing: 'no encontré nada que cambiar. Mira /ping help.',
    replyHint: 'Responde con /ping <tu respuesta completa>',
  },
} as const

function normLang(l?: string): Lang {
  const x = (l ?? '').toLowerCase()
  return x.startsWith('pt') ? 'pt-br' : x.startsWith('es') ? 'es' : 'en'
}
let curLang: Lang | undefined
const tx = (l?: Lang) => STR[l ?? curLang ?? 'en']

function splitArgs(s: string): string[] {
  const out: string[] = []
  const re = /"([^"]*)"|(\S+)/g
  let m: RegExpExecArray | null
  while ((m = re.exec(s))) out.push(m[1] ?? m[2] ?? '')
  // "/ping ping test" ou o próprio nome repetido: ignora.
  while (out.length > 0 && /^\/?ping(:ping)?$/i.test(out[0] ?? '')) out.shift()
  return out
}

let bin: string | undefined

async function binary($: any, alt = false): Promise<string> {
  if (bin && !alt) return bin
  const { platform } = await $.session.info()
  const dir = `${$.plugin.root}/bin`
  const path =
    platform === 'windows'
      ? `${dir}/claude-ping-windows.exe`
      : platform === 'macos'
        ? `${dir}/claude-ping-darwin`
        : `${dir}/claude-ping-linux-${alt ? 'aarch64' : 'x86_64'}`
  if (!alt) bin = path
  return path
}

async function ping($: any, args: string[]): Promise<{ ok: boolean; text: string }> {
  try {
    const r = await $.process.run([await binary($), ...args], { timeoutMs: 20000 })
    return { ok: r.exitCode === 0, text: (r.stdout || r.stderr || '').trimEnd() }
  } catch (err) {
    try {
      // Linux ARM: o primeiro palpite (x86_64) não roda; tenta o outro e guarda.
      const other = await binary($, true)
      const r = await $.process.run([other, ...args], { timeoutMs: 20000 })
      bin = other
      return { ok: r.exitCode === 0, text: (r.stdout || r.stderr || '').trimEnd() }
    } catch {
      return { ok: false, text: `${tx().notRun}: ${String(err)}` }
    }
  }
}

async function refresh($: any, note?: string) {
  const r = await ping($, ['status', '--json'])
  let fresh: PingView
  try {
    const status = JSON.parse(r.text) as PingStatus
    curLang = normLang(status.lang)
    fresh = { status, note }
  } catch {
    fresh = { error: r.text || tx().noAnswer, note }
  }
  await update($, view, () => fresh)
}

// Idioma do Ping (config > ambiente > sistema), via status --json.
async function langOf($: any): Promise<string | undefined> {
  try {
    return (JSON.parse((await ping($, ['status', '--json'])).text) as PingStatus).lang
  } catch {
    return undefined
  }
}

async function act($: any, args: string[]) {
  const r = await ping($, args)
  await refresh($, r.text.split('\n')[0])
}

// Frase livre: o modelo traduz em formas curtas (mesmas regras do commands/ping.md), o mod roda e mostra.
const RULES = `You translate a user's request about "Ping", a notification tool for Claude Code, into its CLI short forms.
Answer ONLY with JSON: {"commands": [["arg1","arg2"], ...], "ask": "<one short question, or empty>"}.
Each command is the argv list of one CLI run. For rule/quiet/mode add, put the user's original phrase in --text.
Prefer sensible defaults over asking. "this", "esse", "este", "aqui", "here", "this project", "current project" mean the CURRENT project: 'mute this [time]', 'off this', 'on this' (never ask which project then). No time given: use the CLI default ('mute' = 1h, 'mute this' = 8h).
Times: a duration ('30m', '2h', '1d') or a clock time, always passed as the user said it, never do date math yourself: 'until 18:00', 'until 6pm', 'until tomorrow' (the CLI makes it tomorrow 09:00 and prints that), 'tomorrow 8am', 'until lunch'. 'mute', 'mute this', 'mute project <name>', 'snooze' and 'remind' accept them.
Ask only when it is truly impossible to act (for example which of two named projects). When you must ask, write the question in the user's language and END it with how to answer as a full command, e.g. "Responda com: /ping silencia esse projeto por 2 horas".
Out of scope (summaries, history, answering permission prompts): no commands, say so briefly in "ask".

Short forms (types: done=terminou, permission=permissão, waiting=esperando, error=erro, subagent, task, denied, connector, compact):
- 'on' / 'off', 'mute <time>' (e.g. 'mute 2h', 'mute until 6pm', 'mute until tomorrow'), 'unmute', 'once', 'only here', 'only <type>', 'all'
- 'mute project <name> [time]', 'off project <name>', 'on project <name>', 'mute this [time]', 'off this', 'on this'
- '<type> on|silent|off', '<type> sound <Name|file|default|none>'
- 'short <secs|off>', 'focus on|off', 'dnd on|off', 'presentation on|off', 'burst on|off', 'detail full|short|private', 'voice on|off|list|test|auto|<name>'
- 'delay permission|waiting <secs>', 'away <secs|time>', 'snooze <time>', 'escalation on|off', 'escalation steps 0,5,15', 'tray on|off', 'tray hotkey Ctrl+Alt+P'
- 'quiet add --days daily|weekdays|weekend|mon,tue --from 12:00 --to 13:00 [--only error,permission] [--off] --text "<original phrase>"', 'quiet list', 'quiet rm <n>', 'quiet clear'
- 'rule add [--type T] [--project P] [--contains WORD] [--min 5m] [--branch B] [--phone] [--webhook] [--voice] [--sound S] [--urgent] [--mute] [--silent] [--force] --text "<original phrase>"', 'rules', 'rule rm <id or phrase>', 'rule on|off <id>'
- 'mode add <name> --types error,permission[:silent] [--sound S] [--phone] --text "<phrase>"', 'mode <name>', 'mode off', 'mode list', 'mode rm <name>'
- 'remind 30m review the PR', 'reminders', 'reminders clear'
- 'phone' (setup: QR code image for the ntfy app + test push), 'phone test|off|private on|details on|reset|server <url>|show [--text]', 'webhook <url>|test|off|details on'
- 'sounds', 'lang pt-br|en|es|auto', 'test [type]', 'doctor', 'reset'

Examples:
- "silencia tudo por 1 hora" / "modo reunião" -> 'mute 1h'
- "silencia tudo até as 18h" -> 'mute until 18:00'
- "silencia esse projeto por 2 horas" -> 'mute this 2h'
- "silencia esse projeto até amanhã" / "mute this project until tomorrow" -> 'mute this until tomorrow'
- "silencia el proyecto hasta mañana" -> 'mute this until tomorrow'
- "desliga os avisos daqui" -> 'off this'
- "se o deploy falhar me manda no celular" -> 'rule add --type error --contains deploy --phone --text "se o deploy falhar me manda no celular"'
- "silencia todo dia das 12h às 13h" -> 'quiet add --days daily --from 12:00 --to 13:00 --text "..."'
- "fim de semana só erro" -> 'quiet add --days weekend --from 00:00 --to 24:00 --only error --text "..."'
- "cria um modo deploy: só erro e permissão, som alto, celular" -> 'mode add deploy --types error,permission --sound Looping.Alarm4 --phone --text "..."'
- "lembra em 30 min de revisar o PR" -> 'remind 30m revisar o PR'
- "apaga a regra do deploy" -> 'rule rm deploy'

Never offer to summarize the session, answer questions about history, or answer permission prompts: that is out of scope for Ping.
`

const PLAN_SCHEMA = {
  type: 'object',
  properties: {
    commands: { type: 'array', items: { type: 'array', items: { type: 'string' } } },
    ask: { type: 'string' },
  },
  required: ['commands', 'ask'],
  additionalProperties: false,
}

async function sentence($: any, text: string): Promise<string> {
  if (!curLang) await refresh($)
  const t = tx()
  const r = await $.model.complete({ model: 'sonnet', system: RULES, prompt: text, schema: PLAN_SCHEMA, maxTokens: 1024 })
  if (!r.isAnswered) return t.cantUnderstand(String(r.reason))
  let plan: { commands?: unknown; ask?: unknown }
  try {
    plan = JSON.parse(String(r.text).replace(/^```(?:json)?\s*|\s*```$/g, ''))
  } catch {
    return t.badSentence
  }
  const cmds = (Array.isArray(plan.commands) ? plan.commands : [])
    .filter((c): c is unknown[] => Array.isArray(c) && c.length > 0 && SHORT.has(String(c[0]).toLowerCase()))
    .map(c => c.map(String))
  const ask = typeof plan.ask === 'string' ? plan.ask : ''
  if (cmds.length === 0) return ask ? `Ping: ${ask}${ask.includes('/ping') ? '' : `
${t.replyHint}`}` : `Ping: ${t.nothing}`
  const out: string[] = []
  for (const c of cmds) out.push(`> ping ${c.join(' ')}\n${(await ping($, c)).text}`)
  if (cmds.some(c => ['rule', 'quiet', 'mode'].includes((c[0] ?? '').toLowerCase()))) out.push((await ping($, ['rules'])).text)
  await refresh($)
  return out.join('\n\n')
}

async function answer($: any, args: string) {
  const parts = splitArgs((args ?? '').trim())
  if (parts.length === 0) {
    void $.ui.open({ id: PANE, title: 'Ping' })
    await refresh($)
    const r = await ping($, [])
    return { text: r.text, isTextDisplayOnly: true as const }
  }
  if (isShortForm(parts)) {
    const r = await ping($, parts)
    await refresh($)
    return { text: r.text, isTextDisplayOnly: true as const }
  }
  return undefined
}

export const register: Register = on => {
  on('session.start', async ($, e, next) => {
    await $.command.register({ name: 'ping', description: tx(curLang ?? normLang(await langOf($))).description })
    return next(e)
  })

  // /ping: forma curta responde na hora; frase vai para o Claude pela skill do plugin.
  on('command.run', { command: 'ping' }, async ($, e) => {
    const done = await answer($, e.args)
    if (done) return done
    return { text: await sentence($, splitArgs(e.args ?? '').join(' ')), isTextDisplayOnly: true as const }
  })

  // Com o mod ativo, /ping já cobre tudo: esconde /ping:ping do menu (digitado por extenso ainda roda).
  // Sem suporte a mods este hook não existe e o /ping:ping continua visível.
  on('command.describe', { command: 'ping:ping' }, ($, e, next) => next({ ...e, isHidden: true }))

  // /ping:ping: formas curtas respondem na hora; frases seguem para o modelo.
  on('command.run', { command: 'ping:ping' }, async ($, e, next) => {
    const done = await answer($, e.args)
    return done ?? next(e)
  })

  on('ui.render', { component: 'Pane', requestId: PANE }, async ($, e) => {
    const { Box, Text, Button } = $.ui.resolve(e)
    const v = await read($, view)
    const s = v.status
    const t = tx(s ? normLang(s.lang) : undefined)
    if (!s) {
      return (
        <Box flexDirection="column">
          <Text dimColor>{v.error ?? t.reading}</Text>
          <Button key="reload" onPress={() => refresh($)}>{t.refresh}</Button>
        </Box>
      )
    }
    const state = !s.enabled ? t.stateOff : s.mute_until ? `${t.mutedUntil} ${s.mute_until}` : t.stateOn
    const modeLabel: Record<string, string> = { on: t.on, silent: t.silent, off: t.off }
    const detail = s.detail === 'short' || s.detail === 'private' ? s.detail : 'full'
    const detailLabel: Record<string, string> = { full: t.detailFull, short: t.detailShort, private: t.detailPrivate }
    return (
      <Box flexDirection="column" gap={1}>
        <Box flexDirection="column">
          <Text bold>Ping {s.version}</Text>
          <Text>
            {t.state}: <Text bold color={s.enabled && !s.mute_until ? 'green' : 'yellow'}>{state}</Text>
            {s.mode ? <Text dimColor> · {t.mode} {s.mode}</Text> : null}
          </Text>
        </Box>
        <Box flexDirection="row" gap={1} flexWrap="wrap">
          {s.enabled ? (
            <Button key="off" onPress={() => act($, ['off'])}>{t.turnOff}</Button>
          ) : (
            <Button key="on" variant="primary" onPress={() => act($, ['on'])}>{t.turnOn}</Button>
          )}
          {s.mute_until ? (
            <Button key="unmute" onPress={() => act($, ['unmute'])}>{t.unmute}</Button>
          ) : null}
          {s.mute_until ? null : <Button key="m30" onPress={() => act($, ['mute', '30m'])}>{t.mute30}</Button>}
          {s.mute_until ? null : <Button key="m60" onPress={() => act($, ['mute', '1h'])}>{t.mute60}</Button>}
          <Button key="test" onPress={() => act($, ['test', 'stop'])}>{t.test}</Button>
        </Box>
        <Box flexDirection="column">
          <Text dimColor>{t.types}</Text>
          {s.types.map(ty => (
            <Button key={`t-${ty.type}`} onPress={() => act($, [ty.type, NEXT_MODE[ty.mode] ?? 'on'])}>
              {ty.label.padEnd(13)}{' '}
              <Text
                color={ty.mode === 'on' ? 'green' : ty.mode === 'silent' ? 'yellow' : undefined}
                dimColor={ty.mode === 'off'}
              >
                {modeLabel[ty.mode] ?? ty.mode}
              </Text>
            </Button>
          ))}
        </Box>
        <Button key="detail" onPress={() => act($, ['detail', NEXT_DETAIL[detail]])}>
          {t.detail}: <Text bold>{detailLabel[detail]}</Text>
        </Button>
        <Text dimColor>
          {t.phone}: {s.phone ? t.phoneOn : t.phoneOff} · {t.voice}: {s.voice ? t.voiceOn : t.voiceOff} · {t.rules}: {s.rules}
        </Text>
        {v.note ? <Text dimColor>{v.note}</Text> : null}
        <Button key="close" role="dismiss" onPress={() => $.ui.close({ id: PANE })}>{t.close}</Button>
      </Box>
    )
  })
}
