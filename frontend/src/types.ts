export type AuthType = 'password' | 'key' | 'agent'
export type TunnelType = 'local' | 'remote' | 'dynamic'
export type ServerStatus = 'idle' | 'connecting' | 'connected' | 'reconnecting' | 'failed' | 'disconnecting'
export type TunnelStatus = 'off' | 'listening' | 'error'

export interface Group { id: string; name: string; color: string; sort: number }

export interface Auth {
  type: AuthType
  password?: string
  passwordRef?: string
  keyPath?: string
  keyMaterial?: string
  keyMaterialRef?: string
  passphrase?: string
  passphraseRef?: string
  useAgent?: boolean
}

export interface Launch { kind: string; urlOrCmd: string; args?: string[] }
export interface HealthCheck { enabled: boolean; kind: string; httpPath?: string; intervalSec: number; timeoutSec: number }

export interface Server {
  id: string
  name: string
  groupId?: string
  host: string
  port: number
  user: string
  auth: Auth
  jumpIds?: string[]
  keepaliveSec: number
  timeoutSec: number
  autoConnect: boolean
  tags?: string[]
  notes?: string
  color?: string
}

export interface Tunnel {
  id: string
  serverId: string
  name: string
  type: TunnelType
  enabled: boolean
  bindAddr: string
  localPort: number
  remoteHost?: string
  remotePort?: number
  launch: Launch
  healthCheck: HealthCheck
  notes?: string
}

export interface SceneItem { serverId: string; tunnelIds?: string[]; all: boolean }
export interface Scene { id: string; name: string; isDefault: boolean; items: SceneItem[] }

export interface AppSettings {
  lang: string
  theme: string
  startOnLogin: boolean
  closeToTray: boolean
  notifyDisconnect: boolean
  notifyReconnect: boolean
  defaultKeepaliveSec: number
  defaultBind: string
  logRetentionDays: number
  updateRepo: string
}

export interface Config {
  version: number
  groups: Group[]
  servers: Server[]
  tunnels: Tunnel[]
  scenes: Scene[]
  settings: AppSettings
  lastRunning: string[]
  activeScene?: string
}

export interface TunnelRuntime {
  id: string
  status: TunnelStatus
  localPort: number
  conns: number
  bytesIn: number
  bytesOut: number
  error?: string
  healthy?: boolean | null
}

export interface ServerRuntime {
  id: string
  status: ServerStatus
  error?: string
  errorCode?: string
  rttMs: number
  connectedAt?: string
  attempt: number
  tunnels: TunnelRuntime[]
}

export interface RuntimeSnapshot { servers: ServerRuntime[]; activeScene?: string }

export interface LogEvent {
  ts: string
  level: string
  serverId?: string
  tunnelId?: string
  code: string
  message: string
}

export interface HostKeyPrompt {
  serverId: string
  host: string
  port: number
  algo: string
  fingerprint: string
  changed: boolean
}

export interface TestResult { ok: boolean; step: string; message: string; latencyMs: number }
export interface ImportResult { servers: Server[]; tunnels: Tunnel[]; message: string }
export interface TemplateSpec {
  id: string; name: string; type: string; localPort: number
  remoteHost: string; remotePort: number; launchKind: string; launchUrl: string
}
export interface KnownHost { host: string; algo: string; fingerprint: string }
export interface UpdateInfo { current: string; latest: string; url: string; available: boolean; notes: string }

export const emptyLaunch = (): Launch => ({ kind: 'none', urlOrCmd: '' })
export const emptyHealth = (): HealthCheck => ({ enabled: false, kind: 'tcp', intervalSec: 15, timeoutSec: 3 })
export const emptyAuth = (): Auth => ({ type: 'password' })
