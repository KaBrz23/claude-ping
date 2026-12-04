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
  'privacy', 'snippet', 'voice', 'lang', 'phone', 'webhook', 'tray', 'reset', 'remind', 'rule', 'snooze',
  'escalation', 'away', 'stop', 'done', 'terminou', 'permission', 'permissao', 'waiting', 'esperando',
  'error', 'erro', 'subagent', 'subagente', 'task', 'tarefa', 'denied', 'negada', 'connector', 'conector',
  'compact', 'compactando',
])
const NEXT_MODE: Record<string, string> = { on: 'silent', silent: 'off', off: 'on' }
const MODE_LABEL: Record<string, string> = { on: 'com som', silent: 'sem som', off: 'desligado' }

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
      return { ok: false, text: `Ping não rodou: ${String(err)}` }
    }
  }
}

async function refresh($: any, note?: string) {
  const r = await ping($, ['status', '--json'])
  let fresh: PingView
  try {
    fresh = { status: JSON.parse(r.text) as PingStatus, note }
  } catch {
    fresh = { error: r.text || 'sem resposta do ping', note }
  }
  await update($, view, () => fresh)
}

async function act($: any, args: string[]) {
  const r = await ping($, args)
  await refresh($, r.text.split('\n')[0])
}

async function answer($: any, args: string) {
  const parts = splitArgs((args ?? '').trim())
  if (parts.length === 0) {
    void $.ui.open({ id: PANE, title: 'Ping' })
    await refresh($)
    const r = await ping($, [])
    return { text: r.text, isTextDisplayOnly: true as const }
  }
  if (SHORT.has((parts[0] ?? '').toLowerCase())) {
    const r = await ping($, parts)
    await refresh($)
    return { text: r.text, isTextDisplayOnly: true as const }
  }
  return undefined
}

export const register: Register = on => {
  on('session.start', async ($, e, next) => {
    await $.command.register({
      name: 'ping',
      description: 'Ping: avisos do Claude Code. Sem nada abre o painel; aceita formas curtas ou uma frase.',
    })
    return next(e)
  })

  // /ping: forma curta responde na hora; frase vai para o Claude pela skill do plugin.
  on('command.run', { command: 'ping' }, async ($, e) => {
    const done = await answer($, e.args)
    if (done) return done
    void $.prompt.submit({ text: `/ping:ping ${e.args}` })
    return { text: 'Ping: pedindo ao Claude para aplicar a frase.', isTextDisplayOnly: true as const }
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
    if (!s) {
      return (
        <Box flexDirection="column">
          <Text dimColor>{v.error ?? 'Lendo o estado do ping...'}</Text>
          <Button key="reload" onPress={() => refresh($)}>Atualizar</Button>
        </Box>
      )
    }
    const state = !s.enabled ? 'desligado' : s.mute_until ? `silenciado até ${s.mute_until}` : 'ligado'
    return (
      <Box flexDirection="column" gap={1}>
        <Box flexDirection="column">
          <Text bold>Ping {s.version}</Text>
          <Text>
            Estado: <Text bold color={s.enabled && !s.mute_until ? 'green' : 'yellow'}>{state}</Text>
            {s.mode ? <Text dimColor> · modo {s.mode}</Text> : null}
          </Text>
        </Box>
        <Box flexDirection="row" gap={1} flexWrap="wrap">
          {s.enabled ? (
            <Button key="off" onPress={() => act($, ['off'])}>Desligar</Button>
          ) : (
            <Button key="on" variant="primary" onPress={() => act($, ['on'])}>Ligar</Button>
          )}
          {s.mute_until ? (
            <Button key="unmute" onPress={() => act($, ['unmute'])}>Tirar silêncio</Button>
          ) : null}
          {s.mute_until ? null : <Button key="m30" onPress={() => act($, ['mute', '30m'])}>Silenciar 30 min</Button>}
          {s.mute_until ? null : <Button key="m60" onPress={() => act($, ['mute', '1h'])}>Silenciar 1 h</Button>}
          <Button key="test" onPress={() => act($, ['test', 'terminou'])}>Testar</Button>
        </Box>
        <Box flexDirection="column">
          <Text dimColor>Avisos (clique para trocar: com som, sem som, desligado)</Text>
          {s.types.map(t => (
            <Button key={`t-${t.type}`} onPress={() => act($, [t.label, NEXT_MODE[t.mode] ?? 'on'])}>
              {t.label.padEnd(13)}{' '}
              <Text
                color={t.mode === 'on' ? 'green' : t.mode === 'silent' ? 'yellow' : undefined}
                dimColor={t.mode === 'off'}
              >
                {MODE_LABEL[t.mode] ?? t.mode}
              </Text>
            </Button>
          ))}
        </Box>
        <Text dimColor>
          Celular: {s.phone ? 'ligado' : 'desligado'} · voz: {s.voice ? 'ligada' : 'desligada'} · regras: {s.rules}
        </Text>
        {v.note ? <Text dimColor>{v.note}</Text> : null}
        <Button key="close" role="dismiss" onPress={() => $.ui.close({ id: PANE })}>Fechar</Button>
      </Box>
    )
  })
}
