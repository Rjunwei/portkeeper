package tunnel

import (
	"context"
	"sync"
	"time"

	"portkeeper/internal/model"
	"portkeeper/internal/secret"
	"portkeeper/internal/sshx"
)

type Emitter interface {
	EmitSnapshot(s model.RuntimeSnapshot)
	EmitLog(e model.LogEvent)
	EmitToast(title, body, level string)
	RequestHostKey(p model.HostKeyPrompt) (bool, error)
}

type Manager struct {
	mu       sync.Mutex
	sessions map[string]*session
	secrets  secret.Store
	hostKeys *sshx.HostKeys
	emitter  Emitter
	settings model.AppSettings
	wakeStop chan struct{}
}

func NewManager(secrets secret.Store, hostKeys *sshx.HostKeys, emitter Emitter, settings model.AppSettings) *Manager {
	if secrets == nil {
		secrets = secret.NewMemory()
	}
	m := &Manager{
		sessions: map[string]*session{},
		secrets:  secrets,
		hostKeys: hostKeys,
		emitter:  emitter,
		settings: settings,
		wakeStop: make(chan struct{}),
	}
	go m.watchWake()
	return m
}

func (m *Manager) UpdateSettings(s model.AppSettings) {
	m.mu.Lock()
	m.settings = s
	m.mu.Unlock()
}

func (m *Manager) defaultBind() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.settings.DefaultBind == "" {
		return "127.0.0.1"
	}
	return m.settings.DefaultBind
}

func (m *Manager) defaultKeepalive() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.settings.DefaultKeepalive <= 0 {
		return 20
	}
	return m.settings.DefaultKeepalive
}

func (m *Manager) Start(ctx context.Context, srv model.Server, tunnels []model.Tunnel, jumps []model.Server) error {
	m.Stop(srv.ID)
	cctx, cancel := context.WithCancel(ctx)
	sess := &session{
		mgr:      m,
		server:   srv,
		tunnels:  tunnels,
		jumps:    jumps,
		status:   model.StatusConnecting,
		tunState: map[string]*tunRuntime{},
		cancel:   cancel,
	}
	m.mu.Lock()
	m.sessions[srv.ID] = sess
	m.mu.Unlock()
	go sess.run(cctx)
	m.pushSnapshot()
	return nil
}

func (m *Manager) Stop(id string) {
	m.mu.Lock()
	sess := m.sessions[id]
	delete(m.sessions, id)
	m.mu.Unlock()
	if sess != nil {
		sess.Stop()
	}
	m.pushSnapshot()
}

func (m *Manager) StopAll() {
	m.mu.Lock()
	ids := make([]string, 0, len(m.sessions))
	for id := range m.sessions {
		ids = append(ids, id)
	}
	m.mu.Unlock()
	for _, id := range ids {
		m.Stop(id)
	}
}

func (m *Manager) RunningIDs() []string {
	m.mu.Lock()
	list := make([]*session, 0, len(m.sessions))
	ids := make([]string, 0, len(m.sessions))
	for id, s := range m.sessions {
		list = append(list, s)
		ids = append(ids, id)
	}
	m.mu.Unlock()
	out := make([]string, 0, len(list))
	for i, s := range list {
		s.mu.Lock()
		st := s.status
		s.mu.Unlock()
		if st == model.StatusConnected || st == model.StatusConnecting || st == model.StatusReconnecting {
			out = append(out, ids[i])
		}
	}
	return out
}

func (m *Manager) NotifyWake() {
	m.mu.Lock()
	list := make([]*session, 0, len(m.sessions))
	for _, s := range m.sessions {
		list = append(list, s)
	}
	m.mu.Unlock()
	for _, s := range list {
		s.Wake()
	}
}

func (m *Manager) Snapshot() model.RuntimeSnapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	snap := model.RuntimeSnapshot{Servers: []model.ServerRuntime{}}
	for _, s := range m.sessions {
		snap.Servers = append(snap.Servers, s.snapshot())
	}
	return snap
}

func (m *Manager) Close() {
	close(m.wakeStop)
	m.StopAll()
}

func (m *Manager) watchWake() {
	last := time.Now()
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-m.wakeStop:
			return
		case now := <-t.C:
			if now.Sub(last) > 8*time.Second || now.Before(last.Add(-2*time.Second)) {
				m.NotifyWake()
			}
			last = now
		}
	}
}

func (m *Manager) confirmHostKey(p model.HostKeyPrompt) (bool, error) {
	if m.emitter == nil {
		return true, nil
	}
	return m.emitter.RequestHostKey(p)
}

func (m *Manager) emitLog(level model.LogLevel, serverID, tunnelID, code, msg string) {
	e := model.LogEvent{
		TS: time.Now(), Level: level, ServerID: serverID, TunnelID: tunnelID, Code: code, Message: msg,
	}
	if m.emitter != nil {
		m.emitter.EmitLog(e)
	}
}

func (m *Manager) emitToast(title, body, level string) {
	if m.emitter != nil {
		m.emitter.EmitToast(title, body, level)
	}
}

func (m *Manager) onConnected(serverID string) {
	if m.settings.NotifyReconnect {
		m.emitToast("已连接", serverID, "success")
	}
}

func (m *Manager) pushSnapshot() {
	if m.emitter != nil {
		m.emitter.EmitSnapshot(m.Snapshot())
	}
}
