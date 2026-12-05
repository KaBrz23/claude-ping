export type PingType = { type: string; label: string; mode: string; sound: string }

export type PingStatus = {
  version: string
  lang: string
  enabled: boolean
  mute_until?: string
  mode?: string
  phone: boolean
  voice: boolean
  detail?: string
  rules: number
  types: PingType[]
}

export type PingView = { status?: PingStatus; note?: string; error?: string }

declare module 'claude-code' {
  interface PluginState {
    ping: { view: Shaped<PingView> }
  }
}
