package main

import (
	"context"
	"fmt"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"portkeeper/internal/model"
	"portkeeper/internal/secret"
	"portkeeper/internal/service"
	"portkeeper/internal/sshx"
	"portkeeper/internal/store"
	"portkeeper/internal/templates"
	"portkeeper/internal/update"
)

type App struct {
	ctx context.Context
	svc *service.Service
	st  *store.Store
}

func NewApp() *App { return &App{} }

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	st, err := store.Open("")
	if err != nil {
		runtime.LogError(ctx, err.Error())
		st, _ = store.Open("")
	}
	a.st = st
	secrets := secret.Store(secret.NewKeyring())
	hk, err := sshx.OpenKnownHosts("")
	if err != nil {
		runtime.LogError(ctx, "known_hosts: "+err.Error())
	}
	a.svc = service.New(st, secrets, hk, a)
	a.svc.Restore(ctx)
}

func (a *App) shutdown(ctx context.Context) {
	if a.svc != nil {
		a.svc.Close()
	}
}

func (a *App) EmitSnapshot(s model.RuntimeSnapshot) {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "snapshot", s)
	}
}

func (a *App) EmitLog(e model.LogEvent) {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "log", e)
	}
}

func (a *App) EmitToast(title, body, level string) {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "toast", map[string]string{"title": title, "body": body, "level": level})
	}
}

func (a *App) EmitHostKey(p model.HostKeyPrompt) {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "hostkey.confirm", p)
	}
}

func (a *App) GetConfig() model.Config {
	if a.svc == nil {
		return model.DefaultConfig()
	}
	return a.svc.GetConfig()
}

func (a *App) GetSnapshot() model.RuntimeSnapshot {
	if a.svc == nil {
		return model.RuntimeSnapshot{}
	}
	return a.svc.GetSnapshot()
}

func (a *App) SaveSettings(set model.AppSettings) error { return a.svc.SaveSettings(set) }

func (a *App) SaveGroup(g model.Group) (model.Group, error) { return a.svc.SaveGroup(g) }

func (a *App) DeleteGroup(id string) error { return a.svc.DeleteGroup(id) }

func (a *App) SaveServer(srv model.Server) (model.Server, error) { return a.svc.SaveServer(srv) }

func (a *App) DeleteServer(id string) error { return a.svc.DeleteServer(id) }

func (a *App) SaveTunnel(t model.Tunnel) (model.Tunnel, error) { return a.svc.SaveTunnel(t) }

func (a *App) DeleteTunnel(id string) error { return a.svc.DeleteTunnel(id) }

func (a *App) SaveScene(sc model.Scene) (model.Scene, error) { return a.svc.SaveScene(sc) }

func (a *App) DeleteScene(id string) error { return a.svc.DeleteScene(id) }

func (a *App) StartServer(id string) error { return a.svc.StartServer(a.ctx, id) }

func (a *App) StopServer(id string) error { return a.svc.StopServer(id) }

func (a *App) StartAll() error { return a.svc.StartAll(a.ctx) }

func (a *App) StopAll() error { return a.svc.StopAll() }

func (a *App) ApplyScene(id string) error { return a.svc.ApplyScene(a.ctx, id) }

func (a *App) TestConnection(serverID string) model.TestResult {
	return a.svc.TestConnection(serverID)
}

func (a *App) TestRemoteDial(tunnelID string) model.TestResult {
	return a.svc.TestRemoteDial(tunnelID)
}

func (a *App) SuggestFreePort(bind string, preferred int) int {
	return a.svc.SuggestFreePort(bind, preferred)
}

func (a *App) ConfirmHostKey(serverID string, accept bool) {
	a.svc.ConfirmHostKey(serverID, accept)
}

func (a *App) QueryLogs(serverID, level string) []model.LogEvent {
	return a.svc.QueryLogs(serverID, level)
}

func (a *App) ExportLogs() string { return a.svc.ExportLogs() }

func (a *App) ExportSshCommand(serverID string) string { return a.svc.ExportSshCommand(serverID) }

func (a *App) ImportSshCommand(cmd string) (model.ImportResult, error) {
	return a.svc.ImportSshCommand(cmd)
}

func (a *App) ImportSshConfig(content string) (model.ImportResult, error) {
	return a.svc.ImportSshConfig(content)
}

func (a *App) ExportConfig(includeSecrets bool) (string, error) {
	return a.svc.ExportConfig(includeSecrets)
}

func (a *App) ImportConfigJSON(raw string) error { return a.svc.ImportConfigJSON(raw) }

func (a *App) Templates() []templates.Spec { return a.svc.Templates() }

func (a *App) ApplyTemplate(serverID, templateID string) (model.Tunnel, error) {
	return a.svc.ApplyTemplate(serverID, templateID)
}

func (a *App) KnownHosts() []model.KnownHost { return a.svc.KnownHosts() }

func (a *App) DeleteKnownHost(host string) error { return a.svc.DeleteKnownHost(host) }

func (a *App) CheckUpdate() (model.UpdateInfo, error) { return a.svc.CheckUpdate() }

func (a *App) OpenInBrowser(url string) error { return a.svc.OpenInBrowser(url) }

func (a *App) LaunchTunnel(tunnelID string) error { return a.svc.LaunchTunnel(tunnelID) }

func (a *App) CopyText(text string) error {
	if a.ctx == nil {
		return fmt.Errorf("no window")
	}
	runtime.ClipboardSetText(a.ctx, text)
	return nil
}

func (a *App) ShowMainWindow() {
	if a.ctx != nil {
		runtime.WindowShow(a.ctx)
		runtime.WindowUnminimise(a.ctx)
	}
}

func (a *App) HideMainWindow() {
	if a.ctx != nil {
		runtime.WindowHide(a.ctx)
	}
}

func (a *App) QuitApp() {
	if a.svc != nil {
		_ = a.svc.StopAll()
		a.svc.Close()
	}
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
}

func (a *App) Version() string { return update.Version }

func (a *App) beforeClose(ctx context.Context) bool {
	cfg := a.GetConfig()
	if cfg.Settings.CloseToTray {
		runtime.WindowHide(ctx)
		return true
	}
	return false
}
