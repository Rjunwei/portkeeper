import { mockCall } from './mock'
import type {
  AppSettings, Config, Group, HostKeyPrompt, ImportResult, KnownHost,
  LogEvent, RuntimeSnapshot, Scene, Server, TemplateSpec, TestResult, Tunnel, UpdateInfo,
} from './types'

type GoApp = {
  GetConfig(): Promise<Config>
  GetSnapshot(): Promise<RuntimeSnapshot>
  SaveSettings(s: AppSettings): Promise<void>
  SaveGroup(g: Group): Promise<Group>
  DeleteGroup(id: string): Promise<void>
  SaveServer(s: Server): Promise<Server>
  DeleteServer(id: string): Promise<void>
  SaveTunnel(t: Tunnel): Promise<Tunnel>
  DeleteTunnel(id: string): Promise<void>
  SaveScene(s: Scene): Promise<Scene>
  DeleteScene(id: string): Promise<void>
  StartServer(id: string): Promise<void>
  StopServer(id: string): Promise<void>
  StartAll(): Promise<void>
  StopAll(): Promise<void>
  ApplyScene(id: string): Promise<void>
  TestConnection(id: string): Promise<TestResult>
  TestRemoteDial(id: string): Promise<TestResult>
  SuggestFreePort(bind: string, preferred: number): Promise<number>
  ConfirmHostKey(serverId: string, accept: boolean): Promise<void>
  QueryLogs(serverId: string, level: string): Promise<LogEvent[]>
  ExportLogs(): Promise<string>
  ExportSshCommand(serverId: string): Promise<string>
  ImportSshCommand(cmd: string): Promise<ImportResult>
  ImportSshConfig(content: string): Promise<ImportResult>
  ExportConfig(includeSecrets: boolean): Promise<string>
  ImportConfigJSON(raw: string): Promise<void>
  Templates(): Promise<TemplateSpec[]>
  ApplyTemplate(serverId: string, templateId: string): Promise<Tunnel>
  KnownHosts(): Promise<KnownHost[]>
  DeleteKnownHost(host: string): Promise<void>
  CheckUpdate(): Promise<UpdateInfo>
  OpenInBrowser(url: string): Promise<void>
  LaunchTunnel(id: string): Promise<void>
  CopyText(text: string): Promise<void>
  ShowMainWindow(): Promise<void>
  HideMainWindow(): Promise<void>
  QuitApp(): Promise<void>
  Version(): Promise<string>
}

function go(): GoApp | undefined {
  const w = window as unknown as { go?: { main?: { App?: GoApp } } }
  return w.go?.main?.App
}

async function call<T>(name: keyof GoApp, ...args: unknown[]): Promise<T> {
  const a = go()
  if (!a || typeof a[name] !== 'function') {
    return mockCall(String(name), args) as Promise<T>
  }
  return (a[name] as (...a: unknown[]) => Promise<T>)(...args)
}

export const api = {
  getConfig: () => call<Config>('GetConfig'),
  getSnapshot: () => call<RuntimeSnapshot>('GetSnapshot'),
  saveSettings: (s: AppSettings) => call<void>('SaveSettings', s),
  saveGroup: (g: Group) => call<Group>('SaveGroup', g),
  deleteGroup: (id: string) => call<void>('DeleteGroup', id),
  saveServer: (s: Server) => call<Server>('SaveServer', s),
  deleteServer: (id: string) => call<void>('DeleteServer', id),
  saveTunnel: (t: Tunnel) => call<Tunnel>('SaveTunnel', t),
  deleteTunnel: (id: string) => call<void>('DeleteTunnel', id),
  saveScene: (s: Scene) => call<Scene>('SaveScene', s),
  deleteScene: (id: string) => call<void>('DeleteScene', id),
  startServer: (id: string) => call<void>('StartServer', id),
  stopServer: (id: string) => call<void>('StopServer', id),
  startAll: () => call<void>('StartAll'),
  stopAll: () => call<void>('StopAll'),
  applyScene: (id: string) => call<void>('ApplyScene', id),
  testConnection: (id: string) => call<TestResult>('TestConnection', id),
  testRemoteDial: (id: string) => call<TestResult>('TestRemoteDial', id),
  suggestFreePort: (bind: string, preferred: number) => call<number>('SuggestFreePort', bind, preferred),
  confirmHostKey: (serverId: string, accept: boolean) => call<void>('ConfirmHostKey', serverId, accept),
  queryLogs: (serverId: string, level: string) => call<LogEvent[]>('QueryLogs', serverId, level),
  exportLogs: () => call<string>('ExportLogs'),
  exportSshCommand: (id: string) => call<string>('ExportSshCommand', id),
  importSshCommand: (cmd: string) => call<ImportResult>('ImportSshCommand', cmd),
  importSshConfig: (content: string) => call<ImportResult>('ImportSshConfig', content),
  exportConfig: (secrets: boolean) => call<string>('ExportConfig', secrets),
  importConfigJSON: (raw: string) => call<void>('ImportConfigJSON', raw),
  templates: () => call<TemplateSpec[]>('Templates'),
  applyTemplate: (serverId: string, templateId: string) => call<Tunnel>('ApplyTemplate', serverId, templateId),
  knownHosts: () => call<KnownHost[]>('KnownHosts'),
  deleteKnownHost: (host: string) => call<void>('DeleteKnownHost', host),
  checkUpdate: () => call<UpdateInfo>('CheckUpdate'),
  openInBrowser: (url: string) => call<void>('OpenInBrowser', url),
  launchTunnel: (id: string) => call<void>('LaunchTunnel', id),
  copyText: (text: string) => call<void>('CopyText', text),
  quitApp: () => call<void>('QuitApp'),
  version: () => call<string>('Version'),
}

export function onEvent(name: string, cb: (...data: any[]) => void): () => void {
  const w = window as any
  if (w.runtime?.EventsOn) {
    w.runtime.EventsOn(name, cb)
    return () => w.runtime?.EventsOff?.(name)
  }
  return () => {}
}

export type { HostKeyPrompt }
