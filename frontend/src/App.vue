<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import PkCheck from './components/PkCheck.vue'
import PkSelect from './components/PkSelect.vue'
import { api, onEvent } from './api'
import { normalizeLang, translate } from './i18n'
import type {
  AuthType, Config, HostKeyPrompt, LogEvent, RuntimeSnapshot,
  Server, ServerRuntime, TemplateSpec, Tunnel, TunnelRuntime, TunnelType,
} from './types'
import { emptyAuth, emptyHealth, emptyLaunch } from './types'

const cfg = ref<Config>({
  version: 1, groups: [], servers: [], tunnels: [], scenes: [],
  settings: {
    lang: 'zh-CN', theme: 'dark', startOnLogin: false, closeToTray: true,
    notifyDisconnect: true, notifyReconnect: true, defaultKeepaliveSec: 20,
    defaultBind: '127.0.0.1', logRetentionDays: 14, updateRepo: '',
  },
  lastRunning: [],
})
const snap = ref<RuntimeSnapshot>({ servers: [] })
const logs = ref<LogEvent[]>([])
const templates = ref<TemplateSpec[]>([])
const knownHosts = ref<{ host: string; algo: string; fingerprint: string }[]>([])
const version = ref('0.1.0')

const q = ref('')
const consoleOpen = ref(false)
const consoleH = ref(220)
const logFilter = ref<'all' | 'error'>('all')
const logServer = ref('')
const page = ref<'board' | 'settings'>('board')
const focusId = ref<string | null>(null)
const wizard = ref(false)
const wizardStep = ref(1)
const wizardCmd = ref('ssh -L 13306:127.0.0.1:3306 -L 16379:127.0.0.1:6379 user@host')
const wizardAuth = reactive({ type: 'password' as 'password' | 'key' | 'agent', password: '', keyPath: '', passphrase: '' })
const palette = ref(false)
const paletteQ = ref('')
const paletteIdx = ref(0)
const hostkey = ref<HostKeyPrompt | null>(null)
const toast = ref<{ title: string; body: string; level?: string } | null>(null)
const editing = ref(false)
const draft = reactive<Partial<Server> & { auth?: Server['auth'] }>({ auth: emptyAuth() })
const viewMode = ref<'board' | 'strip'>('board')
const quitAsk = ref(false)
const sceneDlg = ref(false)
const sceneName = ref('')
const consoleBody = ref<HTMLElement | null>(null)
const tunEditing = ref(false)
const tunDraft = reactive<Partial<Tunnel>>({})
const lang = computed(() => normalizeLang(cfg.value.settings.lang))
function tr(key: string) {
  return translate(lang.value, key)
}
const groupOptions = computed(() => [
  { value: '', label: tr('ungrouped') },
  ...cfg.value.groups.map(g => ({ value: g.id, label: g.name })),
])
const authOptions = computed(() => [
  { value: 'password', label: tr('authPassword') },
  { value: 'key', label: tr('authKey') },
  { value: 'agent', label: tr('authAgent') },
])
const langOptions = [
  { value: 'zh-CN', label: '中文' },
  { value: 'en', label: 'English' },
]
const themeOptions = computed(() => [
  { value: 'dark', label: tr('themeDark') },
  { value: 'light', label: tr('themeLight') },
  { value: 'system', label: tr('themeSystem') },
])
const logServerOptions = computed(() => [
  { value: '', label: tr('allServers') },
  ...cfg.value.servers.map(s => ({ value: s.id, label: s.name })),
])
const tunTypeOptions = computed(() => [
  { value: 'local', label: tr('tunLocal') },
  { value: 'remote', label: tr('tunRemote') },
  { value: 'dynamic', label: tr('tunDynamic') },
])

const rtMap = computed(() => {
  const m: Record<string, ServerRuntime> = {}
  for (const s of snap.value.servers || []) m[s.id] = s
  return m
})

function statusOf(id: string) {
  return rtMap.value[id]?.status || 'idle'
}
function tunRt(serverId: string, tunId: string): TunnelRuntime | undefined {
  return rtMap.value[serverId]?.tunnels?.find(t => t.id === tunId)
}
function groupName(id?: string) {
  return cfg.value.groups.find(g => g.id === id)?.name || ''
}
function groupColor(id?: string) {
  return cfg.value.groups.find(g => g.id === id)?.color || ''
}
function tunnelsOf(id: string) {
  return (cfg.value.tunnels || []).filter(t => t.serverId === id)
}
function localEndpoint(t: Tunnel) {
  const rt = tunRt(t.serverId, t.id)
  const port = rt?.localPort || t.localPort
  return `${t.bindAddr || '127.0.0.1'}:${port}`
}
function remoteEndpoint(t: Tunnel) {
  if (t.type === 'dynamic') return 'SOCKS5'
  return `${t.remoteHost || '127.0.0.1'}:${t.remotePort || 0}`
}
function typeLabel(t: Tunnel) {
  if (t.type === 'dynamic') return 'D'
  if (t.type === 'remote') return 'R'
  return 'L'
}
function statusLabel(st: string) {
  const v = tr('status.' + st)
  return v.startsWith('status.') ? st : v
}
function logCodeLabel(code: string) {
  const v = tr('log.' + code)
  return v.startsWith('log.') ? code : v
}
function serverName(id?: string) {
  if (!id) return ''
  return cfg.value.servers.find(s => s.id === id)?.name || id.slice(0, 8)
}
function jumpChain(s: Server) {
  const ids = s.jumpIds || []
  if (!ids.length) return ''
  return [...ids.map(id => serverName(id) || id), s.name].join(' → ')
}
function formatTs(ts: string | number | Date | undefined) {
  if (ts == null || ts === '') return ''
  const d = ts instanceof Date ? ts : new Date(ts)
  if (!Number.isNaN(d.getTime())) return d.toLocaleTimeString(lang.value === 'en' ? 'en-GB' : 'zh-CN', { hour12: false })
  return String(ts).slice(11, 19)
}
function groupFp(fp: string) {
  const hex = fp.replace(/^SHA256:/i, '').replace(/[^0-9A-Za-z+/=]/g, '')
  const chunks = hex.match(/.{1,4}/g)
  return (fp.startsWith('SHA256:') ? 'SHA256: ' : '') + (chunks?.join(' ') || fp)
}
function showToast(title: string, body: string, level?: string) {
  toast.value = { title, body, level }
  setTimeout(() => { toast.value = null }, 3200)
}
function filteredLogs() {
  return logs.value.filter(l => {
    if (logFilter.value === 'error' && l.level !== 'error') return false
    if (logServer.value && l.serverId !== logServer.value) return false
    return true
  }).slice(-400)
}
function currentScene() {
  return snap.value.activeScene || cfg.value.activeScene || ''
}
function sceneActive(id: string) {
  return currentScene() === id
}
const visibleServers = computed(() => {
  const qq = q.value.trim().toLowerCase()
  return (cfg.value.servers || []).filter(s => {
    if (!qq) return true
    return [s.name, s.host, s.user, ...(s.tags || [])].join(' ').toLowerCase().includes(qq)
  })
})
const enabledTunnels = computed(() => (cfg.value.tunnels || []).filter(t => t.enabled))
const racks = computed(() => {
  const map = new Map<string, Server[]>()
  for (const s of visibleServers.value) {
    const key = s.groupId || '_none'
    if (!map.has(key)) map.set(key, [])
    map.get(key)!.push(s)
  }
  const entries = [...map.entries()]
  const showHeads = entries.length > 1 || visibleServers.value.length > 4
  return entries.map(([id, servers]) => ({
    id,
    name: id === '_none' ? tr('ungrouped') : (groupName(id) || tr('ungrouped')),
    color: id === '_none' ? '' : groupColor(id),
    servers,
    showHead: showHeads,
  }))
})

async function reload() {
  try {
    cfg.value = await api.getConfig()
    snap.value = await api.getSnapshot()
    templates.value = await api.templates().catch(() => [])
    version.value = await api.version().catch(() => version.value)
  } catch (e) {
    console.warn(e)
  }
}

function applyTheme(theme?: string) {
  const t = theme || cfg.value.settings.theme || 'dark'
  let mode = t
  if (t === 'system') mode = window.matchMedia('(prefers-color-scheme: light)').matches ? 'light' : 'dark'
  document.documentElement.dataset.theme = mode === 'light' ? 'light' : 'dark'
  document.documentElement.style.colorScheme = mode === 'light' ? 'light' : 'dark'
}

watch(() => cfg.value.settings.theme, () => applyTheme(), { immediate: true })
watch(() => consoleOpen.value, (open) => { if (open) scrollLogsToEnd() })
watch(() => [logFilter.value, logServer.value], () => { if (consoleOpen.value) scrollLogsToEnd() })
watch(() => cfg.value.settings.lang, async (now, prev) => {
  document.documentElement.lang = normalizeLang(now)
  if (prev && now && prev !== now) {
    await api.saveSettings(cfg.value.settings).catch(() => {})
  }
})

const offs: Array<() => void> = []
onMounted(async () => {
  await reload()
  applyTheme()
  document.documentElement.lang = lang.value
  logs.value = await api.queryLogs('', '').catch(() => [])
  offs.push(onEvent('snapshot', (s: RuntimeSnapshot) => { snap.value = s }))
  offs.push(onEvent('log', (e: LogEvent) => {
    logs.value = [...logs.value, e].slice(-1500)
    if (consoleOpen.value) scrollLogsToEnd()
  }))
  offs.push(onEvent('toast', (t: any) => {
    showToast(t.title || t.Title, t.body || t.Body, t.level || t.Level)
  }))
  offs.push(onEvent('hostkey.confirm', (p: HostKeyPrompt) => { hostkey.value = p }))
  window.addEventListener('keydown', onKey)
})
onUnmounted(() => {
  offs.forEach(f => f())
  window.removeEventListener('keydown', onKey)
})

function isTypingTarget(el: EventTarget | null) {
  if (!(el instanceof HTMLElement)) return false
  const tag = el.tagName
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || el.isContentEditable
}
function onKey(e: KeyboardEvent) {
  if (isTypingTarget(e.target)) {
    if (e.key === 'Escape') (e.target as HTMLElement).blur()
    return
  }
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault(); palette.value = true; paletteQ.value = ''; paletteIdx.value = 0
  }
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'l') {
    e.preventDefault(); toggleConsole()
  }
  if (!e.ctrlKey && !e.metaKey && !e.altKey && page.value === 'board' && !palette.value && !wizard.value && !editing.value && !tunEditing.value && !sceneDlg.value) {
    if (e.key === '1') { e.preventDefault(); void applyScene('') }
    if (e.key === '2' && cfg.value.scenes[0]) { e.preventDefault(); void applyScene(cfg.value.scenes[0].id) }
    if (e.key === '3' && cfg.value.scenes[1]) { e.preventDefault(); void applyScene(cfg.value.scenes[1].id) }
  }
  if (e.key === 'Escape') {
    if (tunEditing.value) { tunEditing.value = false; return }
    palette.value = false; focusId.value = null; wizard.value = false; hostkey.value = null; editing.value = false; sceneDlg.value = false; quitAsk.value = false
  }
}
function scrollLogsToEnd() {
  nextTick(() => {
    requestAnimationFrame(() => {
      const el = consoleBody.value
      if (el) el.scrollTop = el.scrollHeight
    })
  })
}
async function refreshLogs() {
  try {
    logs.value = await api.queryLogs('', '')
  } catch { /* keep live buffer */ }
  scrollLogsToEnd()
}
function toggleConsole() {
  if (consoleOpen.value) consoleOpen.value = false
  else {
    if (consoleH.value < 120) consoleH.value = 220
    consoleOpen.value = true
    void refreshLogs()
  }
}
function onConsoleDrag(e: MouseEvent) {
  const startY = e.clientY
  const startH = consoleOpen.value ? consoleH.value : 32
  const move = (ev: MouseEvent) => {
    const nh = Math.min(Math.max(32, startH + (startY - ev.clientY)), Math.floor(window.innerHeight * 0.58))
    consoleH.value = nh
    consoleOpen.value = nh > 56
  }
  const up = () => {
    window.removeEventListener('mousemove', move)
    window.removeEventListener('mouseup', up)
  }
  window.addEventListener('mousemove', move)
  window.addEventListener('mouseup', up)
}
function patchServerStatus(id: string, status: ServerRuntime['status']) {
  const list = snap.value.servers || []
  const i = list.findIndex(s => s.id === id)
  if (i >= 0) list[i] = { ...list[i], status }
  else snap.value.servers = [...list, { id, status, rttMs: 0, attempt: 0, tunnels: [] }]
}
async function toggleServer(id: string) {
  const st = statusOf(id)
  const stopping = st === 'connected' || st === 'connecting' || st === 'reconnecting'
  patchServerStatus(id, stopping ? 'disconnecting' : 'connecting')
  try {
    if (stopping) await api.stopServer(id)
    else await api.startServer(id)
  } finally {
    await reload()
  }
}
async function applyScene(id: string) {
  // Optimistic tab highlight so 全部 / 场景按钮立刻切换颜色
  snap.value = { ...snap.value, activeScene: id || undefined }
  cfg.value = { ...cfg.value, activeScene: id || undefined }
  try {
    await api.applyScene(id)
  } finally {
    await reload()
  }
}
async function copyAddr(t: Tunnel) {
  await api.copyText(localEndpoint(t)).catch(() => navigator.clipboard.writeText(localEndpoint(t)))
  showToast(tr('copied'), localEndpoint(t), 'ok')
}
async function openTun(t: Tunnel) {
  try { await api.launchTunnel(t.id) } catch {
    const url = t.launch?.urlOrCmd || `http://${localEndpoint(t)}`
    await api.openInBrowser(url).catch(() => window.open(url, '_blank'))
  }
}

async function runWizard() {
  if (wizardStep.value === 1) {
    const res = await api.importSshCommand(wizardCmd.value)
    await reload()
    const srv = res.servers?.[0]
    if (srv) {
      focusId.value = srv.id
      Object.assign(draft, srv)
    }
    wizardStep.value = 2
    return
  }
  if (wizardStep.value === 2 && focusId.value) {
    const srv = cfg.value.servers.find(s => s.id === focusId.value)
    if (srv) {
      await api.saveServer({
        ...srv,
        auth: {
          type: wizardAuth.type,
          password: wizardAuth.password,
          keyPath: wizardAuth.keyPath,
          passphrase: wizardAuth.passphrase,
        },
      } as Server)
    }
    wizardStep.value = 3
    await reload()
    return
  }
  wizard.value = false
  wizardStep.value = 1
}

async function saveDraft() {
  if (!draft.name || !draft.host) return
  if (!draft.auth) draft.auth = emptyAuth()
  const srv: Server = {
    id: draft.id || '',
    name: String(draft.name),
    host: String(draft.host),
    port: Number(draft.port || 22),
    user: draft.user || 'root',
    groupId: draft.groupId,
    auth: draft.auth,
    jumpIds: draft.jumpIds || [],
    keepaliveSec: Number(draft.keepaliveSec || 20),
    timeoutSec: Number(draft.timeoutSec || 15),
    autoConnect: !!draft.autoConnect,
    tags: draft.tags || [],
    notes: draft.notes || '',
  }
  const saved = await api.saveServer(srv)
  focusId.value = saved.id
  editing.value = false
  await reload()
}

async function addTunnel(serverId: string, spec?: TemplateSpec) {
  const bind = cfg.value.settings.defaultBind || '127.0.0.1'
  if (spec) {
    const port = await api.suggestFreePort(bind, spec.localPort).catch(() => spec.localPort)
    Object.assign(tunDraft, {
      id: '', serverId, name: spec.name, type: (spec.type as TunnelType) || 'local', enabled: true,
      bindAddr: bind, localPort: port, remoteHost: spec.remoteHost || '127.0.0.1', remotePort: spec.remotePort || 0,
      launch: { kind: spec.launchKind || 'none', urlOrCmd: spec.launchUrl || '' },
      healthCheck: emptyHealth(),
    })
  } else {
    const port = await api.suggestFreePort(bind, 18080).catch(() => 18080)
    Object.assign(tunDraft, {
      id: '', serverId, name: '', type: 'local', enabled: true,
      bindAddr: bind, localPort: port, remoteHost: '127.0.0.1', remotePort: 80,
      launch: emptyLaunch(), healthCheck: emptyHealth(),
    })
  }
  tunEditing.value = true
}
function beginEditTunnel(t: Tunnel) {
  Object.assign(tunDraft, JSON.parse(JSON.stringify(t)))
  tunEditing.value = true
}
async function saveTunnelDraft() {
  const serverId = tunDraft.serverId || focusId.value || ''
  if (!serverId) return
  const type = (tunDraft.type || 'local') as TunnelType
  await api.saveTunnel({
    id: tunDraft.id || '',
    serverId,
    name: tunDraft.name || `${typeLabel({ type } as Tunnel)}${tunDraft.localPort || ''}`,
    type,
    enabled: tunDraft.enabled !== false,
    bindAddr: tunDraft.bindAddr || cfg.value.settings.defaultBind || '127.0.0.1',
    localPort: Number(tunDraft.localPort || 0),
    remoteHost: type === 'dynamic' ? '' : (tunDraft.remoteHost || '127.0.0.1'),
    remotePort: type === 'dynamic' ? 0 : Number(tunDraft.remotePort || 0),
    launch: tunDraft.launch || emptyLaunch(),
    healthCheck: tunDraft.healthCheck || emptyHealth(),
    notes: tunDraft.notes,
  })
  tunEditing.value = false
  showToast(tr('saved'), `${tunDraft.bindAddr || '127.0.0.1'}:${tunDraft.localPort}`, 'ok')
  await reload()
}

async function removeServer(id: string) {
  await api.deleteServer(id)
  focusId.value = null
  await reload()
}

const paletteHits = computed(() => {
  const qq = paletteQ.value.trim().toLowerCase()
  const hits: { label: string; hint?: string; run: () => void }[] = [
    { label: tr('paletteAllOn'), hint: '1', run: () => { void api.startAll().then(reload) } },
    { label: tr('paletteAllOff'), run: () => { void api.stopAll().then(reload) } },
    { label: tr('palettePaste'), run: () => { wizard.value = true; wizardStep.value = 1 } },
    { label: tr('paletteSettings'), run: () => { page.value = 'settings' } },
    { label: viewMode.value === 'board' ? tr('paletteStrip') : tr('paletteBoard'), run: () => { viewMode.value = viewMode.value === 'board' ? 'strip' : 'board' } },
  ]
  for (const s of cfg.value.servers) {
    hits.push({ label: `${tr('paletteConnect')} ${s.name}`, run: () => { void api.startServer(s.id).then(reload) } })
    hits.push({ label: `${tr('paletteDisconnect')} ${s.name}`, run: () => { void api.stopServer(s.id).then(reload) } })
    hits.push({ label: `${tr('paletteFocus')} ${s.name}`, run: () => { focusId.value = s.id; page.value = 'board' } })
    for (const tun of tunnelsOf(s.id)) {
      hits.push({ label: `${tr('paletteCopy')} ${localEndpoint(tun)}`, run: () => { void copyAddr(tun) } })
      hits.push({ label: `${tr('paletteOpen')} ${tun.name}`, run: () => { void openTun(tun) } })
    }
  }
  for (const sc of cfg.value.scenes) {
    hits.push({ label: `${tr('paletteScene')} ${sc.name}`, run: () => { void applyScene(sc.id) } })
  }
  if (!qq) return hits.slice(0, 12)
  return hits.filter(h => h.label.toLowerCase().includes(qq)).slice(0, 12)
})

function runPalette(i = paletteIdx.value) {
  const h = paletteHits.value[i]
  if (h) h.run()
  palette.value = false
}

async function saveSettings() {
  await api.saveSettings(cfg.value.settings)
  applyTheme()
  showToast(tr('saved'), tr('settingsSaved'), 'ok')
}

function openSceneDlg() {
  sceneName.value = ''
  sceneDlg.value = true
}
async function confirmScene() {
  const name = sceneName.value.trim()
  if (!name) return
  sceneDlg.value = false
  let ids = cfg.value.servers
    .filter(s => ['connected', 'connecting', 'reconnecting'].includes(statusOf(s.id)))
    .map(s => s.id)
  // 当前没有已连接服务器时，回退为焦点机 / 全部机，避免空场景一点击就把连接全掐掉
  if (!ids.length && focusId.value) ids = [focusId.value]
  if (!ids.length) ids = cfg.value.servers.map(s => s.id)
  await api.saveScene({
    id: '', name, isDefault: cfg.value.scenes.length === 0,
    items: ids.map(serverId => ({ serverId, all: true, tunnelIds: [] })),
  })
  await reload()
}

async function loadKnown() {
  knownHosts.value = await api.knownHosts().catch(() => [])
}

const focused = computed(() => cfg.value.servers.find(s => s.id === focusId.value) || null)

function cableColor(serverId: string) {
  const st = statusOf(serverId)
  if (st === 'reconnecting' || st === 'connecting') return '#e8b44c'
  if (st === 'failed') return '#e06c75'
  if (st === 'connected') {
    const s = cfg.value.servers.find(x => x.id === serverId)
    return groupColor(s?.groupId) || '#5ee2a0'
  }
  return '#3c413c'
}

function serverIndex(id: string) {
  const i = visibleServers.value.findIndex(s => s.id === id)
  return i < 0 ? 0 : i
}

function pathFor(jackIdx: number, serverId: string) {
  const y1 = 28 + jackIdx * 50
  const y2 = 48 + serverIndex(serverId) * 108
  const failed = statusOf(serverId) === 'failed'
  if (failed) return `M 6 ${y1} C 90 ${y1}, 110 ${y1 + 6}, 150 ${y1 + 10} L 168 ${y1 + 34}`
  return `M 6 ${y1} C 100 ${y1}, 120 ${y2}, 292 ${y2}`
}

function cableClass(serverId: string) {
  const st = statusOf(serverId)
  if (st === 'connected') return 'flow'
  if (st === 'reconnecting' || st === 'connecting') return 'pulse'
  return ''
}

function cableViewBox() {
  const h = Math.max(enabledTunnels.value.length * 50 + 40, visibleServers.value.length * 108 + 40, 240)
  return `0 0 300 ${h}`
}

function jumpInput(ev: Event) {
  const v = (ev.target as HTMLInputElement).value
  draft.jumpIds = v.split(',').map(s => s.trim()).filter(Boolean)
}

function startManual() {
  wizard.value = false
  editing.value = true
  focusId.value = null
  Object.assign(draft, {
    id: '', name: '', host: '', port: 22, user: 'root',
    auth: emptyAuth(), keepaliveSec: 20, timeoutSec: 15, autoConnect: false, jumpIds: [],
  })
  page.value = 'board'
}

function authLabel(s: Server) {
  if (s.auth?.type === 'key') return tr('authKey')
  if (s.auth?.type === 'agent') return tr('authAgent')
  return tr('authPassword')
}

function liveServers() {
  return cfg.value.servers.filter(s => ['connected', 'connecting', 'reconnecting', 'failed'].includes(statusOf(s.id))).slice(0, 8)
}
</script>

<template>
  <div class="rail">
    <div class="brand"><span class="brand-mark"></span>PORTKEEPER</div>
    <div class="scenes">
      <button :class="{ on: !currentScene() }" @click="applyScene('')">{{ tr('all') }}</button>
      <button v-for="sc in cfg.scenes" :key="sc.id" :class="{ on: sceneActive(sc.id) }" @click="applyScene(sc.id)">{{ sc.name }}</button>
      <button class="add" :title="tr('saveScene')" @click="openSceneDlg">+</button>
    </div>
    <div class="search-wrap">
      <input class="search" v-model="q" :placeholder="tr('searchPh')" />
      <span class="search-kbd">Ctrl+K</span>
    </div>
    <div class="rail-right">
      <div class="rings">
        <div v-for="s in liveServers()" :key="s.id" class="ring" :class="statusOf(s.id)" :title="s.name + ' · ' + statusLabel(statusOf(s.id))" @click="focusId = s.id; page = 'board'"></div>
      </div>
      <button class="icon-btn" :title="tr('console') + ' Ctrl+L'" @click="toggleConsole">
        <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M2 4h12M2 8h12M2 12h8"/></svg>
        <span>{{ tr('console') }}</span>
      </button>
      <button class="icon-btn" :title="tr('settings')" @click="page = page === 'settings' ? 'board' : 'settings'">
        <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5"><circle cx="8" cy="8" r="2.2"/><path d="M8 2.2v1.4M8 12.4v1.4M2.2 8h1.4M12.4 8h1.4M4 4l1 1M11 11l1 1M12 4l-1 1M5 11l-1 1"/></svg>
        <span>{{ tr('settings') }}</span>
      </button>
      <button class="icon-btn danger" :title="tr('quit')" @click="quitAsk = true">
        <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M4 4l8 8M12 4l-8 8"/></svg>
      </button>
    </div>
  </div>

  <div class="shell">
    <div v-if="page === 'board'" class="board" :class="{ 'strip-mode': viewMode === 'strip' }">
      <div v-if="!cfg.servers.length" class="empty">
        <svg class="ghost-cable" viewBox="0 0 420 84" fill="none">
          <circle cx="28" cy="42" r="8" stroke="#3c413c" stroke-width="2"/>
          <circle cx="392" cy="42" r="8" stroke="#3c413c" stroke-width="2"/>
          <path d="M36 42 C 140 42, 280 42, 384 42" stroke="#3c413c" stroke-width="2" stroke-dasharray="6 8"/>
        </svg>
        <div class="empty-title">{{ tr('emptyTitle') }}</div>
        <div class="empty-sub">{{ tr('emptySub') }}</div>
        <button class="btn primary" @click="wizard = true; wizardStep = 1">{{ tr('pasteSsh') }}</button>
      </div>

      <template v-if="cfg.servers.length && viewMode === 'board'">
        <div class="col">
          <div class="col-head">
            <div class="col-title">{{ tr('localhost') }}</div>
            <button class="mini" @click="wizard = true; wizardStep = 1">{{ tr('connectIn') }}</button>
          </div>
          <div v-for="t in enabledTunnels" :key="t.id" class="jack" :class="{ dim: focusId && focusId !== t.serverId }"
            :title="`${typeLabel(t)} · ${serverName(t.serverId)}`">
            <span class="port" :class="{
              off: (tunRt(t.serverId, t.id)?.status || 'off') === 'off',
              warn: tunRt(t.serverId, t.id)?.status === 'error',
              socks: t.type === 'dynamic',
            }"></span>
            <div class="jack-body">
              <span class="mono">{{ localEndpoint(t) }}</span>
              <div class="jack-actions">
                <button class="mini" @click.stop="copyAddr(t)">{{ tr('copy') }}</button>
                <button class="mini" @click.stop="openTun(t)">{{ tr('open') }}</button>
              </div>
            </div>
            <span class="hole" :title="'→ ' + serverName(t.serverId)"></span>
          </div>
        </div>

        <div class="cables">
          <svg :viewBox="cableViewBox()" preserveAspectRatio="xMidYMin meet">
            <path v-for="(t, i) in enabledTunnels" :key="t.id"
              :d="pathFor(i, t.serverId)" fill="none" :stroke="cableColor(t.serverId)"
              :class="cableClass(t.serverId)"
              :stroke-dasharray="statusOf(t.serverId) === 'reconnecting' ? '6 5' : undefined"
              stroke-width="2" stroke-linecap="round" />
          </svg>
        </div>

        <div class="col">
          <div class="col-head">
            <div class="col-title">{{ tr('remote') }}</div>
            <button class="mini" @click="viewMode = 'strip'">{{ tr('strip') }}</button>
          </div>
          <div v-for="rack in racks" :key="rack.id" class="rack">
            <div v-if="rack.showHead" class="rack-head">
              <span class="rack-swatch" :style="{ background: rack.color || 'var(--line)' }"></span>
              {{ rack.name }}
            </div>
            <div v-for="s in rack.servers" :key="s.id" class="island"
              :class="{ dim: focusId && focusId !== s.id }"
              :style="{ '--accent': groupColor(s.groupId) || 'var(--line)' }"
              @click="focusId = s.id">
              <div class="group">{{ groupName(s.groupId) || tr('ungrouped') }}</div>
              <div class="head">
                <span class="ring" :class="statusOf(s.id)"></span>
                <span class="name">{{ s.name }}</span>
                <span class="rtt" v-if="rtMap[s.id]?.rttMs">{{ rtMap[s.id].rttMs }} ms</span>
                <button class="power" :class="{ on: ['connected','connecting','reconnecting'].includes(statusOf(s.id)) }"
                  :title="statusLabel(statusOf(s.id))" @click.stop="toggleServer(s.id)"><i></i></button>
              </div>
              <div class="ports">
                <span v-for="t in tunnelsOf(s.id)" :key="t.id" class="chip" :class="{ socks: t.type === 'dynamic' }">{{ remoteEndpoint(t) }}</span>
              </div>
              <div class="status-line" :class="{ bad: statusOf(s.id)==='failed', warn: statusOf(s.id)==='reconnecting' }">
                <span>{{ rtMap[s.id]?.error || statusLabel(statusOf(s.id)) }}</span>
                <span v-if="jumpChain(s)">{{ jumpChain(s) }}</span>
              </div>
            </div>
          </div>
        </div>
      </template>

      <div v-if="cfg.servers.length && viewMode === 'strip'" class="strips">
        <div class="col-head">
          <div class="col-title">{{ tr('stripView') }}</div>
          <button class="mini" @click="viewMode = 'board'">{{ tr('boardView') }}</button>
        </div>
        <div v-for="s in visibleServers" :key="s.id" class="strip" :class="{ dim: focusId && focusId !== s.id }" @click="focusId = s.id">
          <button class="power" :class="{ on: ['connected','connecting','reconnecting'].includes(statusOf(s.id)) }" @click.stop="toggleServer(s.id)"><i></i></button>
          <div class="strip-id">
            <span class="name">{{ s.name }}</span>
            <span class="host">{{ s.user }}@{{ s.host }}</span>
          </div>
          <div class="strip-pairs">
            <div v-for="t in tunnelsOf(s.id)" :key="t.id" class="strip-pair">
              <span>{{ localEndpoint(t) }}</span>
              <span class="arrow">→</span>
              <span>{{ remoteEndpoint(t) }}</span>
            </div>
          </div>
          <span class="rtt mono">{{ rtMap[s.id]?.rttMs ? rtMap[s.id].rttMs + ' ms' : statusLabel(statusOf(s.id)) }}</span>
        </div>
      </div>

      <div v-if="focused || (editing && !focused)" class="overlay" @click.self="focusId = null; editing = false; tunEditing = false">
        <div class="faceplate">
          <div class="fp-head" v-if="focused">
            <span class="ring" :class="statusOf(focused.id)"></span>
            <div>
              <h2>{{ focused.name }}</h2>
              <div class="fp-sub">{{ rtMap[focused.id]?.rttMs ? rtMap[focused.id].rttMs + ' ms · ' : '' }}{{ statusLabel(statusOf(focused.id)) }}</div>
            </div>
            <button class="power" :class="{ on: ['connected','connecting','reconnecting'].includes(statusOf(focused.id)) }" @click.stop="toggleServer(focused.id)"><i></i></button>
          </div>
          <div class="fp-head" v-else>
            <h2>{{ tr('newServer') }}</h2>
          </div>

          <div v-if="focused && !editing">
            <div class="section-label">{{ tr('jacks') }}</div>
            <div v-for="t in tunnelsOf(focused.id)" :key="t.id" class="jack-item">
              <div class="jack-row" @dblclick="beginEditTunnel(t)">
                <span class="mono">{{ localEndpoint(t) }}</span>
                <span class="cable-mini" :style="{ background: cableColor(focused.id) }"></span>
                <div class="end">
                  <span class="port" :class="{ socks: t.type === 'dynamic', off: (tunRt(focused.id, t.id)?.status || 'off') === 'off' }"></span>
                  <span class="mono">{{ remoteEndpoint(t) }}</span>
                  <span class="health" :class="{ ok: tunRt(focused.id, t.id)?.healthy === true, bad: tunRt(focused.id, t.id)?.healthy === false }"></span>
                </div>
                <div class="row-actions">
                  <button class="mini" @click="copyAddr(t)">{{ tr('copy') }}</button>
                  <button class="mini" @click="openTun(t)">{{ tr('open') }}</button>
                  <button class="mini" @click="api.testRemoteDial(t.id).then(r => showToast(r.ok ? tr('reachOk') : tr('reachFail'), r.message, r.ok ? 'ok' : 'err'))">{{ tr('testRemote') }}</button>
                  <button class="mini" @click="beginEditTunnel(t)">{{ tr('edit') }}</button>
                  <button class="mini" @click="api.deleteTunnel(t.id).then(() => { if (tunDraft.id === t.id) tunEditing = false; reload() })">{{ tr('delete') }}</button>
                </div>
              </div>
              <div v-if="tunEditing && tunDraft.id === t.id" class="tun-form">
                <div class="form-grid">
                  <div class="field"><label>{{ tr('tunName') }}</label><input v-model="tunDraft.name" /></div>
                  <div class="field">
                    <label>{{ tr('tunType') }}</label>
                    <PkSelect :model-value="tunDraft.type || 'local'" :options="tunTypeOptions" :placeholder="tr('select')" @update:model-value="v => tunDraft.type = v as TunnelType" />
                  </div>
                  <div class="field"><label>{{ tr('tunBind') }}</label><input v-model="tunDraft.bindAddr" placeholder="127.0.0.1" /></div>
                  <div class="field"><label>{{ tr('tunLocalPort') }}</label><input type="number" v-model.number="tunDraft.localPort" /></div>
                  <template v-if="tunDraft.type !== 'dynamic'">
                    <div class="field"><label>{{ tr('tunRemoteHost') }}</label><input v-model="tunDraft.remoteHost" placeholder="127.0.0.1" /></div>
                    <div class="field"><label>{{ tr('tunRemotePort') }}</label><input type="number" v-model.number="tunDraft.remotePort" /></div>
                  </template>
                </div>
                <div class="actions" style="justify-content:flex-start">
                  <button class="btn" @click="tunEditing = false">{{ tr('cancel') }}</button>
                  <button class="btn primary" @click="saveTunnelDraft">{{ tr('save') }}</button>
                </div>
              </div>
            </div>
            <div v-if="tunEditing && !tunDraft.id" class="tun-form tun-form-new">
              <div class="section-label">{{ tr('newJack') }}</div>
              <div class="form-grid">
                <div class="field"><label>{{ tr('tunName') }}</label><input v-model="tunDraft.name" /></div>
                <div class="field">
                  <label>{{ tr('tunType') }}</label>
                  <PkSelect :model-value="tunDraft.type || 'local'" :options="tunTypeOptions" :placeholder="tr('select')" @update:model-value="v => tunDraft.type = v as TunnelType" />
                </div>
                <div class="field"><label>{{ tr('tunBind') }}</label><input v-model="tunDraft.bindAddr" placeholder="127.0.0.1" /></div>
                <div class="field"><label>{{ tr('tunLocalPort') }}</label><input type="number" v-model.number="tunDraft.localPort" /></div>
                <template v-if="tunDraft.type !== 'dynamic'">
                  <div class="field"><label>{{ tr('tunRemoteHost') }}</label><input v-model="tunDraft.remoteHost" placeholder="127.0.0.1" /></div>
                  <div class="field"><label>{{ tr('tunRemotePort') }}</label><input type="number" v-model.number="tunDraft.remotePort" /></div>
                </template>
              </div>
              <div class="actions" style="justify-content:flex-start">
                <button class="btn" @click="tunEditing = false">{{ tr('cancel') }}</button>
                <button class="btn primary" @click="saveTunnelDraft">{{ tr('save') }}</button>
              </div>
            </div>
            <div class="fp-actions">
              <button class="mini" @click="addTunnel(focused.id)">{{ tr('newJack') }}</button>
              <button v-for="tp in templates" :key="tp.id" class="mini" @click="addTunnel(focused.id, tp)">{{ tp.name }}</button>
            </div>
            <div class="fp-meta">
              <span>{{ focused.user }}@{{ focused.host }}:{{ focused.port }}</span>
              <span>{{ authLabel(focused) }}</span>
              <span v-if="jumpChain(focused)">{{ tr('jump') }} {{ jumpChain(focused) }}</span>
            </div>
            <div class="fp-actions">
              <button class="mini" @click="editing = true; Object.assign(draft, JSON.parse(JSON.stringify(focused)))">{{ tr('authEdit') }}</button>
              <button class="mini" @click="api.exportSshCommand(focused.id).then(c => api.copyText(c).then(() => showToast(tr('copied'), c, 'ok')))">{{ tr('copySsh') }}</button>
              <button class="mini" @click="api.testConnection(focused.id).then(r => showToast(r.ok ? tr('connOk') : tr('reachFail'), r.message + ' ' + r.latencyMs + 'ms', r.ok ? 'ok' : 'err'))">{{ tr('testConn') }}</button>
              <button class="mini" @click="removeServer(focused.id)">{{ tr('deleteServer') }}</button>
              <span style="margin-left:auto;color:var(--faint)">{{ tr('escHint') }}</span>
            </div>
          </div>

          <div v-else class="form-grid">
            <div class="field"><label>{{ tr('displayName') }}</label><input v-model="draft.name" /></div>
            <div class="field">
              <label>{{ tr('group') }}</label>
              <PkSelect :model-value="draft.groupId || ''" :options="groupOptions" :placeholder="tr('select')" @update:model-value="v => draft.groupId = v || undefined" />
            </div>
            <div class="field"><label>{{ tr('host') }}</label><input v-model="draft.host" /></div>
            <div class="field"><label>{{ tr('port') }}</label><input type="number" v-model.number="draft.port" /></div>
            <div class="field"><label>{{ tr('user') }}</label><input v-model="draft.user" /></div>
            <div class="field">
              <label>{{ tr('auth') }}</label>
              <PkSelect v-if="draft.auth" :model-value="draft.auth.type" :options="authOptions" :placeholder="tr('select')" @update:model-value="v => draft.auth && (draft.auth.type = v as AuthType)" />
            </div>
            <div class="field" v-if="draft.auth?.type === 'password'"><label>{{ tr('password') }}</label><input type="password" v-model="draft.auth.password" /></div>
            <div class="field" v-if="draft.auth?.type === 'key'"><label>{{ tr('keyPath') }}</label><input v-model="draft.auth.keyPath" /></div>
            <div class="field" v-if="draft.auth?.type === 'key'"><label>{{ tr('keyMaterial') }}</label><textarea v-model="draft.auth.keyMaterial"></textarea></div>
            <div class="field" v-if="draft.auth?.type === 'key'"><label>{{ tr('passphrase') }}</label><input type="password" v-model="draft.auth.passphrase" /></div>
            <div class="field"><label>{{ tr('keepaliveSec') }}</label><input type="number" v-model.number="draft.keepaliveSec" /></div>
            <div class="field"><label>{{ tr('timeoutSec') }}</label><input type="number" v-model.number="draft.timeoutSec" /></div>
            <div class="field"><label>{{ tr('jumpIds') }}</label><input :value="(draft.jumpIds||[]).join(',')" @input="jumpInput" /></div>
            <div class="field field-check">
              <PkCheck :model-value="!!draft.autoConnect" @update:model-value="v => draft.autoConnect = v">{{ tr('autoDial') }}</PkCheck>
            </div>
            <div class="actions" style="grid-column:1/-1">
              <button class="btn" @click="editing = false">{{ tr('cancel') }}</button>
              <button class="btn primary" @click="saveDraft">{{ tr('save') }}</button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div v-else class="settings-page">
      <h2>{{ tr('settings') }}</h2>
      <div class="settings">
        <div class="panel">
          <h3>{{ tr('keepAlive') }}</h3>
          <div class="field"><label>{{ tr('defaultKeepalive') }}</label><input type="number" v-model.number="cfg.settings.defaultKeepaliveSec" /></div>
          <div class="field"><label>{{ tr('defaultBind') }}</label><input v-model="cfg.settings.defaultBind" /></div>
        </div>
        <div class="panel">
          <h3>{{ tr('desktop') }}</h3>
          <PkCheck v-model="cfg.settings.closeToTray">{{ tr('closeToTray') }}</PkCheck>
          <PkCheck v-model="cfg.settings.startOnLogin">{{ tr('startOnLogin') }}</PkCheck>
          <PkCheck v-model="cfg.settings.notifyDisconnect">{{ tr('notifyDisconnect') }}</PkCheck>
          <PkCheck v-model="cfg.settings.notifyReconnect">{{ tr('notifyReconnect') }}</PkCheck>
          <div class="field"><label>{{ tr('language') }}</label>
            <PkSelect v-model="cfg.settings.lang" :options="langOptions" />
          </div>
          <div class="field"><label>{{ tr('theme') }}</label>
            <PkSelect v-model="cfg.settings.theme" :options="themeOptions" />
          </div>
        </div>
        <div class="panel">
          <h3>{{ tr('security') }}</h3>
          <div class="field"><label>{{ tr('updateRepo') }}</label><input v-model="cfg.settings.updateRepo" placeholder="org/portkeeper" /></div>
          <div class="actions" style="justify-content:flex-start;margin-top:8px">
            <button class="btn" @click="api.checkUpdate().then(u => showToast(u.available ? tr('updateAvail')+' '+u.latest : tr('updateLatest'), u.current, 'ok'))">{{ tr('checkUpdate') }}</button>
            <button class="btn" @click="loadKnown">known_hosts</button>
            <button class="btn" @click="api.exportConfig(false).then(txt => api.copyText(txt).then(() => showToast(tr('copied'), tr('configJson'), 'ok')))">{{ tr('exportConfig') }}</button>
          </div>
          <div v-for="h in knownHosts" :key="h.host+h.fingerprint" class="fp-bar">
            <span>{{ h.host }}</span>
            <span>{{ h.algo }}</span>
            <span style="flex:1">{{ groupFp(h.fingerprint) }}</span>
            <button class="mini" @click="api.deleteKnownHost(h.host).then(loadKnown)">{{ tr('delete') }}</button>
          </div>
          <div class="ver">PortKeeper v{{ version }}</div>
        </div>
      </div>
      <div class="panel" style="margin-top:14px">
        <h3>{{ tr('groupsCabinets') }}</h3>
        <div v-for="g in cfg.groups" :key="g.id" class="group-row">
          <input v-model="g.name" />
          <input class="sw" v-model="g.color" />
          <button class="mini" @click="api.saveGroup(g).then(reload)">{{ tr('save') }}</button>
          <button class="mini" @click="api.deleteGroup(g.id).then(reload)">{{ tr('delete') }}</button>
        </div>
        <button class="mini" @click="api.saveGroup({ id:'', name: tr('newGroup'), color:'#5ee2a0', sort: cfg.groups.length }).then(reload)">{{ tr('addGroup') }}</button>
      </div>
      <div class="actions" style="justify-content:flex-start">
        <button class="btn primary" @click="saveSettings">{{ tr('saveSettings') }}</button>
        <button class="btn" @click="page='board'">{{ tr('backBoard') }}</button>
      </div>
    </div>

    <div class="console" :style="{ height: consoleOpen ? consoleH + 'px' : '32px' }">
      <div class="console-handle" @mousedown.prevent="onConsoleDrag" @dblclick="toggleConsole">
        <span class="title" @click.stop="toggleConsole">{{ tr('console') }}</span>
        <div class="filters" @mousedown.stop>
          <button class="mini" :class="{ on: logFilter === 'all' }" @click.stop="logFilter = 'all'">{{ tr('all') }}</button>
          <button class="mini" :class="{ on: logFilter === 'error' }" @click.stop="logFilter = 'error'">{{ tr('error') }}</button>
          <PkSelect v-model="logServer" :options="logServerOptions" :placeholder="tr('allServers')" compact @mousedown.stop />
        </div>
        <button class="mini" style="margin-left:auto" @click.stop="api.exportLogs().then(txt => api.copyText(txt).then(() => showToast(tr('copied'), tr('logs'), 'ok')))">{{ tr('export') }}</button>
      </div>
      <div v-if="consoleOpen" ref="consoleBody" class="console-body">
        <div v-for="(l, i) in filteredLogs()" :key="i" class="log-line" :class="{ err: l.level === 'error', warn: l.level === 'warn' }">
          <span>{{ formatTs(l.ts) }}</span>
          <span class="code">{{ logCodeLabel(l.code) }}</span>
          <span>{{ serverName(l.serverId) }}</span>
          <span>{{ l.message }}</span>
        </div>
      </div>
    </div>
  </div>

  <div v-if="wizard" class="overlay" style="position:fixed;inset:0;z-index:8" @click.self="wizard = false">
    <div class="card wizard">
      <div class="steps">
        <span class="step" :class="{ on: wizardStep === 1 }"><i>1</i> {{ tr('wizardParse') }}</span>
        <span class="step" :class="{ on: wizardStep === 2 }"><i>2</i> {{ tr('wizardAuth') }}</span>
        <span class="step" :class="{ on: wizardStep === 3 }"><i>3</i> {{ tr('wizardPlug') }}</span>
      </div>
      <template v-if="wizardStep === 1">
        <h2 style="margin-top:0">{{ tr('wizardTitle') }}</h2>
        <textarea v-model="wizardCmd" spellcheck="false" placeholder="ssh -L 13306:127.0.0.1:3306 user@host"></textarea>
        <div class="actions">
          <button class="btn" @click="wizard = false">{{ tr('cancel') }}</button>
          <button class="btn" @click="startManual">{{ tr('wizardManual') }}</button>
          <button class="btn primary" @click="runWizard">{{ tr('wizardContinue') }}</button>
        </div>
      </template>
      <template v-else-if="wizardStep === 2">
        <h2 style="margin-top:0">{{ tr('wizardAuth') }}</h2>
        <div class="form-grid">
          <div class="field"><label>{{ tr('auth') }}</label>
            <PkSelect :model-value="wizardAuth.type" :options="authOptions" @update:model-value="v => wizardAuth.type = v as AuthType" />
          </div>
          <div class="field" v-if="wizardAuth.type==='password'"><label>{{ tr('password') }}</label><input type="password" v-model="wizardAuth.password" /></div>
          <div class="field" v-if="wizardAuth.type==='key'"><label>{{ tr('keyPath') }}</label><input v-model="wizardAuth.keyPath" /></div>
          <div class="field" v-if="wizardAuth.type==='key'"><label>{{ tr('passphrase') }}</label><input type="password" v-model="wizardAuth.passphrase" /></div>
        </div>
        <div class="actions"><button class="btn primary" @click="runWizard">{{ tr('wizardSaveNext') }}</button></div>
      </template>
      <template v-else>
        <h2 style="margin-top:0">{{ tr('wizardDoneTitle') }}</h2>
        <p style="color:var(--muted)">{{ tr('wizardDoneBody') }}</p>
        <div class="actions"><button class="btn primary" @click="wizard=false; wizardStep=1">{{ tr('done') }}</button></div>
      </template>
    </div>
  </div>

  <div v-if="hostkey" class="overlay" style="position:fixed;inset:0;z-index:9">
    <div class="card" :class="{ changed: hostkey.changed }">
      <p class="host-title">{{ hostkey.host }}</p>
      <p style="color:var(--muted);margin-top:0">{{ hostkey.changed ? tr('hostkeyChanged') : tr('hostkeyFirst') }}</p>
      <div>{{ hostkey.algo }}</div>
      <p class="fp">{{ groupFp(hostkey.fingerprint) }}</p>
      <div class="actions">
        <button class="btn danger" @click="api.confirmHostKey(hostkey.serverId, false); hostkey=null">{{ tr('reject') }}</button>
        <button class="btn primary" @click="api.confirmHostKey(hostkey.serverId, true); hostkey=null">{{ tr('accept') }}</button>
      </div>
    </div>
  </div>

  <div v-if="palette" class="palette" @click.self="palette=false">
    <div class="box">
      <input v-model="paletteQ" :placeholder="tr('palettePh')" autofocus
        @keydown.down.prevent="paletteIdx = Math.min(paletteIdx+1, paletteHits.length-1)"
        @keydown.up.prevent="paletteIdx = Math.max(paletteIdx-1, 0)"
        @keydown.enter.prevent="runPalette()" />
      <div v-for="(h, i) in paletteHits" :key="h.label" class="hit" :class="{ active: i===paletteIdx }" @click="runPalette(i)">
        <span>{{ h.label }}</span>
        <span v-if="h.hint" class="search-kbd" style="position:static;transform:none">{{ h.hint }}</span>
      </div>
    </div>
  </div>

  <div v-if="sceneDlg" class="overlay" style="position:fixed;inset:0;z-index:9" @click.self="sceneDlg=false">
    <div class="card" style="width:min(420px,92%)">
      <h2 style="margin-top:0">{{ tr('newScene') }}</h2>
      <p style="color:var(--muted);margin-top:0">{{ tr('newSceneHint') }}</p>
      <div class="field"><label>{{ tr('sceneName') }}</label><input v-model="sceneName" :placeholder="tr('sceneNamePh')" autofocus @keydown.enter.prevent="confirmScene" /></div>
      <div class="actions">
        <button class="btn" @click="sceneDlg=false">{{ tr('cancel') }}</button>
        <button class="btn primary" @click="confirmScene">{{ tr('save') }}</button>
      </div>
    </div>
  </div>

  <div v-if="quitAsk" class="overlay" style="position:fixed;inset:0;z-index:9" @click.self="quitAsk=false">
    <div class="card" style="width:min(420px,92%)">
      <h2>{{ tr('quitTitle') }}</h2>
      <p style="color:var(--muted)">{{ tr('quitBody') }}</p>
      <div class="actions">
        <button class="btn" @click="quitAsk=false">{{ tr('cancel') }}</button>
        <button class="btn danger" @click="api.quitApp()">{{ tr('quit') }}</button>
      </div>
    </div>
  </div>

  <div v-if="toast" class="toast" :class="toast.level"><b>{{ toast.title }}</b><div>{{ toast.body }}</div></div>
</template>
