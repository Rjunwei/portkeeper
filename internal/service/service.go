package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"portkeeper/internal/idutil"
	"portkeeper/internal/importx"
	"portkeeper/internal/launch"
	"portkeeper/internal/model"
	"portkeeper/internal/notify"
	"portkeeper/internal/secret"
	"portkeeper/internal/sshx"
	"portkeeper/internal/store"
	"portkeeper/internal/templates"
	"portkeeper/internal/tunnel"
	"portkeeper/internal/update"
)

type UIEvents interface {
	EmitSnapshot(s model.RuntimeSnapshot)
	EmitLog(e model.LogEvent)
	EmitToast(title, body, level string)
	EmitHostKey(p model.HostKeyPrompt)
}

type Service struct {
	store    *store.Store
	secrets  secret.Store
	hostKeys *sshx.HostKeys
	mgr      *tunnel.Manager
	ui       UIEvents

	mu       sync.Mutex
	logs     []model.LogEvent
	pending  map[string]chan bool
	activeSc string
}

func New(st *store.Store, secrets secret.Store, hk *sshx.HostKeys, ui UIEvents) *Service {
	cfg := st.Get()
	s := &Service{
		store:    st,
		secrets:  secrets,
		hostKeys: hk,
		ui:       ui,
		pending:  map[string]chan bool{},
		logs:     []model.LogEvent{},
		activeSc: cfg.ActiveScene,
	}
	s.mgr = tunnel.NewManager(secrets, hk, s, cfg.Settings)
	return s
}

func (s *Service) Manager() *tunnel.Manager { return s.mgr }

func (s *Service) Close() { s.mgr.Close() }

func (s *Service) Restore(ctx context.Context) {
	cfg := s.store.Get()
	ids := cfg.LastRunning
	if cfg.ActiveScene != "" {
		if sc := findScene(cfg, cfg.ActiveScene); sc != nil {
			s.ApplyScene(ctx, sc.ID)
			return
		}
	}
	for _, id := range ids {
		_ = s.StartServer(ctx, id)
	}
	for _, srv := range cfg.Servers {
		if srv.AutoConnect {
			_ = s.StartServer(ctx, srv.ID)
		}
	}
}

// Emitter impl for tunnel.Manager
func (s *Service) EmitSnapshot(snap model.RuntimeSnapshot) {
	snap.ActiveScene = s.activeSc
	if s.ui != nil {
		s.ui.EmitSnapshot(snap)
	}
}

func (s *Service) EmitLog(e model.LogEvent) {
	s.mu.Lock()
	s.logs = append(s.logs, e)
	if len(s.logs) > 2000 {
		s.logs = s.logs[len(s.logs)-1500:]
	}
	s.mu.Unlock()
	if s.ui != nil {
		s.ui.EmitLog(e)
	}
	cfg := s.store.Get()
	if e.Code == tunnel.CodeEOF || e.Code == tunnel.CodeKeepaliveTimeout {
		if cfg.Settings.NotifyDisconnect {
			notify.Desktop("隧道断开", e.Message)
		}
	}
}

func (s *Service) EmitToast(title, body, level string) {
	if s.ui != nil {
		s.ui.EmitToast(title, body, level)
	}
}

func (s *Service) RequestHostKey(p model.HostKeyPrompt) (bool, error) {
	ch := make(chan bool, 1)
	s.mu.Lock()
	s.pending[p.ServerID] = ch
	s.mu.Unlock()
	if s.ui != nil {
		s.ui.EmitHostKey(p)
	}
	select {
	case ok := <-ch:
		return ok, nil
	case <-time.After(2 * time.Minute):
		return false, fmt.Errorf("hostkey confirm timeout")
	}
}

func (s *Service) ConfirmHostKey(serverID string, accept bool) {
	s.mu.Lock()
	ch := s.pending[serverID]
	delete(s.pending, serverID)
	s.mu.Unlock()
	if ch != nil {
		select {
		case ch <- accept:
		default:
		}
	}
}

func (s *Service) GetConfig() model.Config {
	cfg := s.store.Get()
	for i := range cfg.Servers {
		cfg.Servers[i] = model.SanitizeServer(cfg.Servers[i])
	}
	return cfg
}

func (s *Service) GetSnapshot() model.RuntimeSnapshot {
	snap := s.mgr.Snapshot()
	snap.ActiveScene = s.activeSc
	return snap
}

func (s *Service) SaveSettings(set model.AppSettings) error {
	err := s.store.Update(func(cfg *model.Config) error {
		cfg.Settings = set
		return nil
	})
	if err == nil {
		s.mgr.UpdateSettings(set)
	}
	return err
}

func (s *Service) SaveGroup(g model.Group) (model.Group, error) {
	if g.ID == "" {
		g.ID = idutil.New("grp")
	}
	err := s.store.Update(func(cfg *model.Config) error {
		for i, x := range cfg.Groups {
			if x.ID == g.ID {
				cfg.Groups[i] = g
				return nil
			}
		}
		cfg.Groups = append(cfg.Groups, g)
		return nil
	})
	return g, err
}

func (s *Service) DeleteGroup(id string) error {
	return s.store.Update(func(cfg *model.Config) error {
		out := cfg.Groups[:0]
		for _, g := range cfg.Groups {
			if g.ID != id {
				out = append(out, g)
			}
		}
		cfg.Groups = out
		for i := range cfg.Servers {
			if cfg.Servers[i].GroupID == id {
				cfg.Servers[i].GroupID = ""
			}
		}
		return nil
	})
}

func (s *Service) SaveServer(srv model.Server) (model.Server, error) {
	now := time.Now()
	if srv.ID == "" {
		srv.ID = idutil.New("srv")
		srv.CreatedAt = now
	}
	srv.UpdatedAt = now
	if srv.Port == 0 {
		srv.Port = 22
	}
	if srv.KeepaliveSec == 0 {
		srv.KeepaliveSec = s.store.Get().Settings.DefaultKeepalive
	}
	if err := s.persistSecrets(&srv.Auth, srv.ID); err != nil {
		return srv, err
	}
	err := s.store.Update(func(cfg *model.Config) error {
		for i, x := range cfg.Servers {
			if x.ID == srv.ID {
				cfg.Servers[i] = srv
				return nil
			}
		}
		cfg.Servers = append(cfg.Servers, srv)
		return nil
	})
	return model.SanitizeServer(srv), err
}

func (s *Service) DeleteServer(id string) error {
	s.mgr.Stop(id)
	return s.store.Update(func(cfg *model.Config) error {
		out := cfg.Servers[:0]
		for _, x := range cfg.Servers {
			if x.ID != id {
				out = append(out, x)
			}
		}
		cfg.Servers = out
		tunnels := cfg.Tunnels[:0]
		for _, t := range cfg.Tunnels {
			if t.ServerID != id {
				tunnels = append(tunnels, t)
			}
		}
		cfg.Tunnels = tunnels
		return nil
	})
}

func (s *Service) SaveTunnel(t model.Tunnel) (model.Tunnel, error) {
	if t.ID == "" {
		t.ID = idutil.New("tun")
	}
	if t.BindAddr == "" {
		t.BindAddr = s.store.Get().Settings.DefaultBind
	}
	if t.Type == "" {
		t.Type = model.TunnelLocal
	}
	err := s.store.Update(func(cfg *model.Config) error {
		for i, x := range cfg.Tunnels {
			if x.ID == t.ID {
				cfg.Tunnels[i] = t
				return nil
			}
		}
		cfg.Tunnels = append(cfg.Tunnels, t)
		return nil
	})
	return t, err
}

func (s *Service) DeleteTunnel(id string) error {
	return s.store.Update(func(cfg *model.Config) error {
		out := cfg.Tunnels[:0]
		for _, t := range cfg.Tunnels {
			if t.ID != id {
				out = append(out, t)
			}
		}
		cfg.Tunnels = out
		return nil
	})
}

func (s *Service) SaveScene(sc model.Scene) (model.Scene, error) {
	if sc.ID == "" {
		sc.ID = idutil.New("scn")
	}
	err := s.store.Update(func(cfg *model.Config) error {
		if sc.IsDefault {
			for i := range cfg.Scenes {
				cfg.Scenes[i].IsDefault = false
			}
		}
		for i, x := range cfg.Scenes {
			if x.ID == sc.ID {
				cfg.Scenes[i] = sc
				return nil
			}
		}
		cfg.Scenes = append(cfg.Scenes, sc)
		return nil
	})
	return sc, err
}

func (s *Service) DeleteScene(id string) error {
	return s.store.Update(func(cfg *model.Config) error {
		out := cfg.Scenes[:0]
		for _, x := range cfg.Scenes {
			if x.ID != id {
				out = append(out, x)
			}
		}
		cfg.Scenes = out
		return nil
	})
}

func (s *Service) persistSecrets(a *model.Auth, serverID string) error {
	if a.Password != "" {
		ref := "pw_" + serverID
		if err := s.secrets.Set(ref, a.Password); err != nil {
			return err
		}
		a.PasswordRef = ref
		a.Password = ""
	}
	if a.KeyMaterial != "" {
		ref := "key_" + serverID
		if err := s.secrets.Set(ref, a.KeyMaterial); err != nil {
			return err
		}
		a.KeyMaterialRef = ref
		a.KeyMaterial = ""
	}
	if a.Passphrase != "" {
		ref := "pp_" + serverID
		if err := s.secrets.Set(ref, a.Passphrase); err != nil {
			return err
		}
		a.PassphraseRef = ref
		a.Passphrase = ""
	}
	return nil
}

func (s *Service) StartServer(ctx context.Context, id string) error {
	cfg := s.store.Get()
	srv := findServer(cfg, id)
	if srv == nil {
		return fmt.Errorf("server not found")
	}
	tuns := tunnelsOf(cfg, id)
	jumps := resolveJumps(cfg, *srv)
	if err := s.mgr.Start(ctx, *srv, tuns, jumps); err != nil {
		return err
	}
	_ = s.store.Update(func(c *model.Config) error {
		c.LastRunning = uniqAppend(c.LastRunning, id)
		return nil
	})
	return nil
}

func (s *Service) StopServer(id string) error {
	s.mgr.Stop(id)
	_ = s.store.Update(func(c *model.Config) error {
		out := c.LastRunning[:0]
		for _, x := range c.LastRunning {
			if x != id {
				out = append(out, x)
			}
		}
		c.LastRunning = out
		return nil
	})
	return nil
}

func (s *Service) StartAll(ctx context.Context) error {
	cfg := s.store.Get()
	for _, srv := range cfg.Servers {
		_ = s.StartServer(ctx, srv.ID)
	}
	return nil
}

func (s *Service) StopAll() error {
	s.mgr.StopAll()
	_ = s.store.Update(func(c *model.Config) error {
		c.LastRunning = nil
		return nil
	})
	return nil
}

func (s *Service) ApplyScene(ctx context.Context, id string) error {
	if id == "" {
		s.activeSc = ""
		_ = s.store.Update(func(c *model.Config) error {
			c.ActiveScene = ""
			return nil
		})
		s.EmitSnapshot(s.mgr.Snapshot())
		return nil
	}
	cfg := s.store.Get()
	sc := findScene(cfg, id)
	if sc == nil {
		return fmt.Errorf("scene not found")
	}
	// 空场景只切换选中态，避免误把现有连接全部掐掉
	if len(sc.Items) > 0 {
		want := map[string]bool{}
		for _, it := range sc.Items {
			want[it.ServerID] = true
		}
		running := s.mgr.RunningIDs()
		for _, rid := range running {
			if !want[rid] {
				_ = s.StopServer(rid)
			}
		}
		for _, it := range sc.Items {
			_ = s.StartServer(ctx, it.ServerID)
		}
	}
	s.activeSc = id
	_ = s.store.Update(func(c *model.Config) error {
		c.ActiveScene = id
		return nil
	})
	s.EmitSnapshot(s.mgr.Snapshot())
	return nil
}

func (s *Service) TestConnection(serverID string) model.TestResult {
	cfg := s.store.Get()
	srv := findServer(cfg, serverID)
	if srv == nil {
		return model.TestResult{OK: false, Step: "lookup", Message: "server not found"}
	}
	start := time.Now()
	jumps := resolveJumps(cfg, *srv)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	hk := s.hostKeys.Callback(srv.ID, srv.Host, srv.Port, s.RequestHostKey)
	cli, err := sshx.Dial(ctx, *srv, jumps, s.secrets, hk)
	if err != nil {
		return model.TestResult{OK: false, Step: "ssh", Message: err.Error(), Latency: int(time.Since(start).Milliseconds())}
	}
	_ = cli.Close()
	return model.TestResult{OK: true, Step: "ssh", Message: "ok", Latency: int(time.Since(start).Milliseconds())}
}

func (s *Service) TestRemoteDial(tunnelID string) model.TestResult {
	cfg := s.store.Get()
	var tun *model.Tunnel
	for i := range cfg.Tunnels {
		if cfg.Tunnels[i].ID == tunnelID {
			tun = &cfg.Tunnels[i]
			break
		}
	}
	if tun == nil {
		return model.TestResult{OK: false, Step: "lookup", Message: "tunnel not found"}
	}
	srv := findServer(cfg, tun.ServerID)
	if srv == nil {
		return model.TestResult{OK: false, Step: "lookup", Message: "server not found"}
	}
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	hk := s.hostKeys.Callback(srv.ID, srv.Host, srv.Port, s.RequestHostKey)
	cli, err := sshx.Dial(ctx, *srv, resolveJumps(cfg, *srv), s.secrets, hk)
	if err != nil {
		return model.TestResult{OK: false, Step: "ssh", Message: err.Error()}
	}
	defer cli.Close()
	rh := tun.RemoteHost
	if rh == "" {
		rh = "127.0.0.1"
	}
	c, err := cli.Dial("tcp", fmt.Sprintf("%s:%d", rh, tun.RemotePort))
	if err != nil {
		return model.TestResult{OK: false, Step: "remote", Message: err.Error(), Latency: int(time.Since(start).Milliseconds())}
	}
	_ = c.Close()
	return model.TestResult{OK: true, Step: "remote", Message: "ok", Latency: int(time.Since(start).Milliseconds())}
}

func (s *Service) SuggestFreePort(bind string, preferred int) int {
	return tunnel.SuggestFreePort(bind, preferred)
}

func (s *Service) QueryLogs(serverID, level string) []model.LogEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]model.LogEvent, 0, len(s.logs))
	for _, e := range s.logs {
		if serverID != "" && e.ServerID != serverID {
			continue
		}
		if level != "" && string(e.Level) != level && !(level == "error" && e.Level == model.LogError) {
			continue
		}
		out = append(out, e)
	}
	return out
}

func (s *Service) ExportLogs() string {
	logs := s.QueryLogs("", "")
	var b strings.Builder
	for _, e := range logs {
		fmt.Fprintf(&b, "%s  %-6s  %-18s  %-16s  %s\n", e.TS.Format("15:04:05"), e.Level, e.Code, e.ServerID, e.Message)
	}
	return b.String()
}

func (s *Service) ExportSshCommand(serverID string) string {
	cfg := s.store.Get()
	srv := findServer(cfg, serverID)
	if srv == nil {
		return ""
	}
	return importx.ExportSSHCommand(*srv, tunnelsOf(cfg, serverID), resolveJumps(cfg, *srv))
}

func (s *Service) ImportSshCommand(cmd string) (model.ImportResult, error) {
	res, err := importx.ParseSSHCommand(cmd)
	if err != nil {
		return res, err
	}
	s.applyImport(res)
	return res, nil
}

func (s *Service) ImportSshConfig(content string) (model.ImportResult, error) {
	res, err := importx.ParseSSHConfig(content)
	if err != nil {
		return res, err
	}
	s.applyImport(res)
	return res, nil
}

func (s *Service) applyImport(res model.ImportResult) {
	for _, srv := range res.Servers {
		_, _ = s.SaveServer(srv)
	}
	for _, t := range res.Tunnels {
		_, _ = s.SaveTunnel(t)
	}
}

func (s *Service) ExportConfig(includeSecrets bool) (string, error) {
	cfg := s.store.Get()
	if !includeSecrets {
		for i := range cfg.Servers {
			cfg.Servers[i] = model.SanitizeServer(cfg.Servers[i])
			cfg.Servers[i].Auth.PasswordRef = ""
			cfg.Servers[i].Auth.KeyMaterialRef = ""
			cfg.Servers[i].Auth.PassphraseRef = ""
		}
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	return string(b), err
}

func (s *Service) ImportConfigJSON(raw string) error {
	var cfg model.Config
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return err
	}
	return s.store.Update(func(c *model.Config) error {
		if len(cfg.Servers) > 0 {
			c.Servers = append(c.Servers, cfg.Servers...)
		}
		if len(cfg.Tunnels) > 0 {
			c.Tunnels = append(c.Tunnels, cfg.Tunnels...)
		}
		if len(cfg.Groups) > 0 {
			c.Groups = append(c.Groups, cfg.Groups...)
		}
		if len(cfg.Scenes) > 0 {
			c.Scenes = append(c.Scenes, cfg.Scenes...)
		}
		return nil
	})
}

func (s *Service) Templates() []templates.Spec { return templates.All() }

func (s *Service) ApplyTemplate(serverID, templateID string) (model.Tunnel, error) {
	for _, spec := range templates.All() {
		if spec.ID == templateID {
			t := templates.Apply(serverID, spec)
			t.ID = idutil.New("tun")
			return s.SaveTunnel(t)
		}
	}
	return model.Tunnel{}, fmt.Errorf("unknown template")
}

func (s *Service) KnownHosts() []model.KnownHost {
	if s.hostKeys == nil {
		return nil
	}
	return s.hostKeys.List()
}

func (s *Service) DeleteKnownHost(host string) error {
	if s.hostKeys == nil {
		return fmt.Errorf("no known_hosts")
	}
	return s.hostKeys.Delete(host)
}

func (s *Service) CheckUpdate() (model.UpdateInfo, error) {
	return update.Check(s.store.Get().Settings.UpdateRepo)
}

func (s *Service) OpenInBrowser(url string) error { return launch.OpenURL(url) }

func (s *Service) LaunchTunnel(tunnelID string) error {
	cfg := s.store.Get()
	for _, t := range cfg.Tunnels {
		if t.ID == tunnelID {
			l := t.Launch
			if l.Kind == "browser" && l.URLOrCmd == "" {
				bind := t.BindAddr
				if bind == "" {
					bind = "127.0.0.1"
				}
				l.URLOrCmd = fmt.Sprintf("http://%s:%d", bind, t.LocalPort)
				l.Kind = "browser"
			}
			return launch.Run(l)
		}
	}
	return fmt.Errorf("tunnel not found")
}

func findServer(cfg model.Config, id string) *model.Server {
	for i := range cfg.Servers {
		if cfg.Servers[i].ID == id {
			return &cfg.Servers[i]
		}
	}
	return nil
}

func findScene(cfg model.Config, id string) *model.Scene {
	for i := range cfg.Scenes {
		if cfg.Scenes[i].ID == id {
			return &cfg.Scenes[i]
		}
	}
	return nil
}

func tunnelsOf(cfg model.Config, serverID string) []model.Tunnel {
	var out []model.Tunnel
	for _, t := range cfg.Tunnels {
		if t.ServerID == serverID {
			out = append(out, t)
		}
	}
	return out
}

func resolveJumps(cfg model.Config, srv model.Server) []model.Server {
	var out []model.Server
	for _, jid := range srv.JumpIDs {
		if j := findServer(cfg, jid); j != nil {
			out = append(out, *j)
		}
	}
	return out
}

func uniqAppend(ids []string, id string) []string {
	for _, x := range ids {
		if x == id {
			return ids
		}
	}
	return append(ids, id)
}
