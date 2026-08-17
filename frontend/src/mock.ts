import type {
  Config, Group, ImportResult, KnownHost, LogEvent, RuntimeSnapshot,
  Scene, Server, TemplateSpec, TestResult, Tunnel, UpdateInfo,
} from './types'
import { emptyAuth, emptyHealth, emptyLaunch } from './types'

function nowIso() { return new Date().toISOString() }

const groups: Group[] = [
  { id: 'g-prod', name: '生产', color: '#5ee2a0', sort: 0 },
  { id: 'g-home', name: '家里', color: '#7aa2f7', sort: 1 },
]

const servers: Server[] = [
  {
    id: 's-mysql', name: 'prod-mysql', groupId: 'g-prod', host: '10.0.1.12', port: 22,
    user: 'root', auth: { type: 'key', keyPath: '~/.ssh/id_ed25519' }, jumpIds: ['s-bastion'],
    keepaliveSec: 20, timeoutSec: 15, autoConnect: true, tags: ['mysql'],
  },
  {
    id: 's-k8s', name: 'dev-k8s', groupId: 'g-prod', host: '10.0.2.8', port: 22,
    user: 'ubuntu', auth: { type: 'password' }, jumpIds: [],
    keepaliveSec: 20, timeoutSec: 15, autoConnect: false, tags: ['k8s'],
  },
  {
    id: 's-nas', name: 'home-nas', groupId: 'g-home', host: '192.168.1.20', port: 22,
    user: 'admin', auth: { type: 'agent', useAgent: true }, jumpIds: [],
    keepaliveSec: 30, timeoutSec: 15, autoConnect: false, tags: ['nas'],
  },
  {
    id: 's-bastion', name: 'bastion', groupId: 'g-prod', host: 'jump.example.net', port: 22,
    user: 'jump', auth: { type: 'key', keyPath: '~/.ssh/id_ed25519' }, jumpIds: [],
    keepaliveSec: 20, timeoutSec: 15, autoConnect: false, tags: ['jump'],
  },
]

const tunnels: Tunnel[] = [
  { id: 't-mysql', serverId: 's-mysql', name: 'MySQL', type: 'local', enabled: true, bindAddr: '127.0.0.1', localPort: 13306, remoteHost: '127.0.0.1', remotePort: 3306, launch: { kind: 'none', urlOrCmd: '' }, healthCheck: emptyHealth() },
  { id: 't-redis', serverId: 's-mysql', name: 'Redis', type: 'local', enabled: true, bindAddr: '127.0.0.1', localPort: 16379, remoteHost: '127.0.0.1', remotePort: 6379, launch: emptyLaunch(), healthCheck: emptyHealth() },
  { id: 't-k8s', serverId: 's-k8s', name: 'API', type: 'local', enabled: true, bindAddr: '127.0.0.1', localPort: 16443, remoteHost: '127.0.0.1', remotePort: 6443, launch: emptyLaunch(), healthCheck: emptyHealth() },
  { id: 't-socks', serverId: 's-nas', name: 'SOCKS', type: 'dynamic', enabled: true, bindAddr: '127.0.0.1', localPort: 1080, launch: emptyLaunch(), healthCheck: emptyHealth() },
]

const scenes: Scene[] = [
  { id: 'sc-work', name: '上班', isDefault: true, items: [{ serverId: 's-mysql', all: true, tunnelIds: [] }, { serverId: 's-k8s', all: true, tunnelIds: [] }] },
  { id: 'sc-home', name: '回家', isDefault: false, items: [{ serverId: 's-nas', all: true, tunnelIds: [] }] },
]

let config: Config = {
  version: 1, groups, servers, tunnels, scenes,
  settings: {
    lang: 'zh-CN', theme: 'dark', startOnLogin: false, closeToTray: true,
    notifyDisconnect: true, notifyReconnect: true, defaultKeepaliveSec: 20,
    defaultBind: '127.0.0.1', logRetentionDays: 14, updateRepo: '',
  },
  lastRunning: ['s-mysql'], activeScene: 'sc-work',
}

let snap: RuntimeSnapshot = {
  activeScene: 'sc-work',
  servers: [
    { id: 's-mysql', status: 'connected', rttMs: 28, attempt: 1, tunnels: [
      { id: 't-mysql', status: 'listening', localPort: 13306, conns: 12, bytesIn: 0, bytesOut: 0, healthy: true },
      { id: 't-redis', status: 'listening', localPort: 16379, conns: 2, bytesIn: 0, bytesOut: 0, healthy: true },
    ] },
    { id: 's-k8s', status: 'reconnecting', rttMs: 0, error: '空闲被掐，4s 后重连', attempt: 3, tunnels: [
      { id: 't-k8s', status: 'error', localPort: 16443, conns: 0, bytesIn: 0, bytesOut: 0, error: 'broken pipe', healthy: false },
    ] },
    { id: 's-nas', status: 'idle', rttMs: 0, attempt: 0, tunnels: [
      { id: 't-socks', status: 'off', localPort: 1080, conns: 0, bytesIn: 0, bytesOut: 0 },
    ] },
    { id: 's-bastion', status: 'idle', rttMs: 0, attempt: 0, tunnels: [] },
  ],
}

let logs: LogEvent[] = [
  { ts: nowIso(), level: 'info', serverId: 's-mysql', code: 'connected', message: '会话建立，复用 2 条映射' },
  { ts: nowIso(), level: 'warn', serverId: 's-k8s', code: 'keepalive_timeout', message: '空闲被掐，1.2s 后重连' },
]

const templates: TemplateSpec[] = [
  { id: 'mysql', name: 'MySQL', type: 'local', localPort: 13306, remoteHost: '127.0.0.1', remotePort: 3306, launchKind: 'none', launchUrl: '' },
  { id: 'redis', name: 'Redis', type: 'local', localPort: 16379, remoteHost: '127.0.0.1', remotePort: 6379, launchKind: 'none', launchUrl: '' },
  { id: 'socks', name: 'SOCKS5', type: 'dynamic', localPort: 1080, remoteHost: '', remotePort: 0, launchKind: 'none', launchUrl: '' },
]

function clone<T>(v: T): T { return JSON.parse(JSON.stringify(v)) }

function ensureRt(id: string) {
  let s = snap.servers.find(x => x.id === id)
  if (!s) {
    s = { id, status: 'idle', rttMs: 0, attempt: 0, tunnels: [] }
    snap.servers.push(s)
  }
  return s
}

export async function mockCall(name: string, args: unknown[]): Promise<unknown> {
  switch (name) {
    case 'GetConfig': return clone(config)
    case 'GetSnapshot': return clone(snap)
    case 'SaveSettings': config.settings = clone(args[0] as Config['settings']); return
    case 'SaveGroup': {
      const g = { ...(args[0] as Group) }
      if (!g.id) g.id = 'g-' + Math.random().toString(36).slice(2, 8)
      const i = config.groups.findIndex(x => x.id === g.id)
      if (i >= 0) config.groups[i] = g; else config.groups.push(g)
      return clone(g)
    }
    case 'DeleteGroup':
      config.groups = config.groups.filter(g => g.id !== args[0])
      return
    case 'SaveServer': {
      const s = { ...(args[0] as Server), auth: { ...emptyAuth(), ...(args[0] as Server).auth } }
      if (!s.id) s.id = 's-' + Math.random().toString(36).slice(2, 8)
      const i = config.servers.findIndex(x => x.id === s.id)
      if (i >= 0) config.servers[i] = s; else config.servers.push(s)
      ensureRt(s.id)
      return clone(s)
    }
    case 'DeleteServer':
      config.servers = config.servers.filter(s => s.id !== args[0])
      config.tunnels = config.tunnels.filter(t => t.serverId !== args[0])
      snap.servers = snap.servers.filter(s => s.id !== args[0])
      return
    case 'SaveTunnel': {
      const t = { ...(args[0] as Tunnel) }
      if (!t.id) t.id = 't-' + Math.random().toString(36).slice(2, 8)
      const i = config.tunnels.findIndex(x => x.id === t.id)
      if (i >= 0) config.tunnels[i] = t; else config.tunnels.push(t)
      return clone(t)
    }
    case 'DeleteTunnel':
      config.tunnels = config.tunnels.filter(t => t.id !== args[0])
      return
    case 'SaveScene': {
      const sc = { ...(args[0] as Scene) }
      if (!sc.id) sc.id = 'sc-' + Math.random().toString(36).slice(2, 8)
      const i = config.scenes.findIndex(x => x.id === sc.id)
      if (i >= 0) config.scenes[i] = sc; else config.scenes.push(sc)
      return clone(sc)
    }
    case 'DeleteScene':
      config.scenes = config.scenes.filter(s => s.id !== args[0])
      return
    case 'StartServer':
    case 'StopServer': {
      const id = String(args[0])
      const rt = ensureRt(id)
      rt.status = name === 'StartServer' ? 'connected' : 'idle'
      rt.rttMs = name === 'StartServer' ? 24 : 0
      rt.error = ''
      rt.tunnels = config.tunnels.filter(t => t.serverId === id).map(t => ({
        id: t.id, status: name === 'StartServer' ? 'listening' : 'off',
        localPort: t.localPort, conns: name === 'StartServer' ? 1 : 0, bytesIn: 0, bytesOut: 0,
      }))
      logs.push({ ts: nowIso(), level: 'info', serverId: id, code: name === 'StartServer' ? 'connected' : 'stopped', message: name === 'StartServer' ? '已连接' : '已断开' })
      return
    }
    case 'StartAll':
      for (const s of config.servers) await mockCall('StartServer', [s.id])
      return
    case 'StopAll':
      for (const s of snap.servers) { s.status = 'idle'; s.tunnels = s.tunnels.map(t => ({ ...t, status: 'off', conns: 0 })) }
      return
    case 'ApplyScene': {
      const id = String(args[0] || '')
      config.activeScene = id || undefined
      snap.activeScene = id || undefined
      if (!id) return
      const sc = config.scenes.find(x => x.id === id)
      if (!sc || !sc.items.length) return
      const want = new Set(sc.items.map(it => it.serverId))
      for (const s of snap.servers) {
        if (want.has(s.id)) {
          s.status = 'connected'
          s.tunnels = config.tunnels.filter(t => t.serverId === s.id).map(t => ({
            id: t.id, status: 'listening', localPort: t.localPort, conns: 0, bytesIn: 0, bytesOut: 0, healthy: true,
          }))
        } else {
          s.status = 'idle'
          s.rttMs = 0
          s.tunnels = s.tunnels.map(t => ({ ...t, status: 'off', conns: 0 }))
        }
      }
      return
    }
    case 'TestConnection':
    case 'TestRemoteDial':
      return { ok: true, step: 'dial', message: 'mock ok', latencyMs: 18 } satisfies TestResult
    case 'SuggestFreePort': return Number(args[1]) || 18080
    case 'ConfirmHostKey': return
    case 'QueryLogs': return clone(logs)
    case 'ExportLogs': return logs.map(l => `${l.ts} ${l.code} ${l.message}`).join('\n')
    case 'ExportSshCommand': {
      const s = config.servers.find(x => x.id === args[0])
      if (!s) return ''
      const ts = config.tunnels.filter(t => t.serverId === s.id)
      const L = ts.map(t => t.type === 'dynamic' ? `-D ${t.localPort}` : `-L ${t.localPort}:${t.remoteHost}:${t.remotePort}`).join(' ')
      return `ssh ${L} ${s.user}@${s.host}`
    }
    case 'ImportSshCommand': {
      const cmd = String(args[0] || '')
      const host = /(?:\s|^)([\w.-]+@[\w.-]+)/.exec(cmd)?.[1] || 'user@host'
      const [user, hostname] = host.split('@')
      const s: Server = {
        id: 's-' + Math.random().toString(36).slice(2, 8), name: hostname, host: hostname, port: 22,
        user: user || 'root', auth: emptyAuth(), keepaliveSec: 20, timeoutSec: 15, autoConnect: false,
      }
      config.servers.push(s)
      ensureRt(s.id)
      const re = /-L\s+(\d+):([\w.-]+):(\d+)/g
      let m: RegExpExecArray | null
      while ((m = re.exec(cmd))) {
        const t: Tunnel = {
          id: 't-' + Math.random().toString(36).slice(2, 8), serverId: s.id, name: `L${m[1]}`, type: 'local',
          enabled: true, bindAddr: '127.0.0.1', localPort: Number(m[1]), remoteHost: m[2], remotePort: Number(m[3]),
          launch: emptyLaunch(), healthCheck: emptyHealth(),
        }
        config.tunnels.push(t)
      }
      return { servers: [s], tunnels: config.tunnels.filter(t => t.serverId === s.id), message: 'ok' } satisfies ImportResult
    }
    case 'ImportSshConfig': return { servers: [], tunnels: [], message: 'mock' }
    case 'ExportConfig': return JSON.stringify(config, null, 2)
    case 'ImportConfigJSON': return
    case 'Templates': return clone(templates)
    case 'ApplyTemplate': {
      const spec = templates.find(t => t.id === args[1])
      if (!spec) throw new Error('no template')
      const t: Tunnel = {
        id: 't-' + Math.random().toString(36).slice(2, 8), serverId: String(args[0]), name: spec.name,
        type: spec.type as Tunnel['type'], enabled: true, bindAddr: '127.0.0.1', localPort: spec.localPort,
        remoteHost: spec.remoteHost, remotePort: spec.remotePort, launch: emptyLaunch(), healthCheck: emptyHealth(),
      }
      config.tunnels.push(t)
      return clone(t)
    }
    case 'KnownHosts': return [{ host: '10.0.1.12:22', algo: 'ssh-ed25519', fingerprint: 'SHA256:AbCdEf0123456789abcdef0123456789ABCD' }] satisfies KnownHost[]
    case 'DeleteKnownHost': return
    case 'CheckUpdate': return { current: '0.1.0', latest: '0.1.0', url: '', available: false, notes: '' } satisfies UpdateInfo
    case 'OpenInBrowser':
    case 'LaunchTunnel':
    case 'CopyText':
      try { await navigator.clipboard.writeText(String(args[0] || '')) } catch { /* ignore */ }
      return
    case 'ShowMainWindow':
    case 'HideMainWindow':
    case 'QuitApp': return
    case 'Version': return '0.1.0-demo'
    default: throw new Error('mock missing: ' + name)
  }
}
