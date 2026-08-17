package tunnel

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/crypto/ssh"

	"portkeeper/internal/model"
	"portkeeper/internal/sshx"
)

type session struct {
	mgr     *Manager
	server  model.Server
	tunnels []model.Tunnel
	jumps   []model.Server

	mu       sync.Mutex
	client   *ssh.Client
	cancel   context.CancelFunc
	status   model.ServerStatus
	errCode  string
	errMsg   string
	rtt      time.Duration
	attempt  int
	started  *time.Time
	tunState map[string]*tunRuntime
	bytesIn  atomic.Int64
	bytesOut atomic.Int64
	stopOnce sync.Once
	manual   atomic.Bool
}

type tunRuntime struct {
	id        string
	status    model.TunnelStatus
	localPort int
	conns     atomic.Int32
	err       string
	healthy   *bool
	ln        net.Listener
}

func (s *session) run(ctx context.Context) {
	delay := time.Duration(0)
	for {
		if s.manual.Load() || ctx.Err() != nil {
			s.setStatus(model.StatusIdle, "", "")
			return
		}
		if delay > 0 {
			s.mu.Lock()
			s.attempt++
			attempt := s.attempt
			s.mu.Unlock()
			s.setStatus(model.StatusReconnecting, "", fmt.Sprintf("重连中 %ds", int((delay/time.Second)+1)))
			s.mgr.emitLog(model.LogInfo, s.server.ID, "", "reconnecting", fmt.Sprintf("第 %d 次重连", attempt))
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		} else {
			s.setStatus(model.StatusConnecting, "", "")
			s.mgr.emitLog(model.LogInfo, s.server.ID, "", "connecting", "正在握手")
		}
		err := s.connect(ctx)
		if err != nil {
			code := Classify(err)
			s.mgr.emitLog(model.LogError, s.server.ID, "", code, err.Error())
			if s.manual.Load() || !Retryable(code) {
				s.setStatus(model.StatusFailed, code, err.Error())
				return
			}
			delay = NextBackoff(delay)
			continue
		}
		delay = 0
		s.mu.Lock()
		c := s.client
		s.mu.Unlock()
		if c != nil {
			_ = c.Wait()
		}
		s.closeListeners()
		if s.manual.Load() || ctx.Err() != nil {
			s.setStatus(model.StatusIdle, "", "")
			return
		}
		s.mgr.emitLog(model.LogWarn, s.server.ID, "", CodeEOF, "连接断开")
		delay = time.Second
	}
}

func (s *session) connect(ctx context.Context) error {
	var hk ssh.HostKeyCallback
	if s.mgr.hostKeys != nil {
		hk = s.mgr.hostKeys.Callback(s.server.ID, s.server.Host, s.server.Port, s.mgr.confirmHostKey)
	}
	client, err := sshx.Dial(ctx, s.server, s.jumps, s.mgr.secrets, hk)
	if err != nil {
		return err
	}
	s.mu.Lock()
	if s.client != nil {
		_ = s.client.Close()
	}
	s.client = client
	s.mu.Unlock()

	now := time.Now()
	s.mu.Lock()
	s.started = &now
	s.attempt = 0
	s.mu.Unlock()

	if err := s.startForwards(ctx, client); err != nil {
		_ = client.Close()
		return err
	}
	s.setStatus(model.StatusConnected, "", "")
	s.mgr.emitLog(model.LogInfo, s.server.ID, "", "connected", "会话已建立")
	s.mgr.onConnected(s.server.ID)
	go s.keepalive(ctx, client)
	return nil
}

func (s *session) startForwards(ctx context.Context, client *ssh.Client) error {
	s.mu.Lock()
	if s.tunState == nil {
		s.tunState = map[string]*tunRuntime{}
	}
	s.mu.Unlock()
	for _, t := range s.tunnels {
		if !t.Enabled {
			s.setTun(t.ID, &tunRuntime{id: t.ID, status: model.TunnelOff, localPort: t.LocalPort})
			continue
		}
		tr := &tunRuntime{id: t.ID, localPort: t.LocalPort, status: model.TunnelListening}
		bind := t.BindAddr
		if bind == "" {
			bind = s.mgr.defaultBind()
		}
		port := t.LocalPort
		if t.Type != model.TunnelRemote && port == 0 {
			port = SuggestFreePort(bind, 10000)
			tr.localPort = port
		}
		switch t.Type {
		case model.TunnelLocal, "":
			ln, err := net.Listen("tcp", net.JoinHostPort(bind, strconv.Itoa(port)))
			if err != nil {
				tr.status = model.TunnelError
				tr.err = CodePortInUse
				s.setTun(t.ID, tr)
				s.mgr.emitLog(model.LogError, s.server.ID, t.ID, CodePortInUse, err.Error())
				continue
			}
			tr.ln = ln
			tr.localPort = ln.Addr().(*net.TCPAddr).Port
			s.setTun(t.ID, tr)
			tt := t
			go s.acceptLocal(ctx, client, ln, tt, tr)
			go s.healthLoop(tt, tr)
		case model.TunnelDynamic:
			ln, err := net.Listen("tcp", net.JoinHostPort(bind, strconv.Itoa(port)))
			if err != nil {
				tr.status = model.TunnelError
				tr.err = CodePortInUse
				s.setTun(t.ID, tr)
				continue
			}
			tr.ln = ln
			tr.localPort = ln.Addr().(*net.TCPAddr).Port
			s.setTun(t.ID, tr)
			go s.acceptDynamic(ctx, client, ln, tr)
		case model.TunnelRemote:
			rhost := t.RemoteHost
			if rhost == "" {
				rhost = "127.0.0.1"
			}
			rport := t.RemotePort
			ln, err := client.Listen("tcp", net.JoinHostPort(rhost, strconv.Itoa(rport)))
			if err != nil {
				tr.status = model.TunnelError
				tr.err = CodeListenFailed
				s.setTun(t.ID, tr)
				s.mgr.emitLog(model.LogError, s.server.ID, t.ID, CodeListenFailed, err.Error())
				continue
			}
			tr.ln = ln
			s.setTun(t.ID, tr)
			tt := t
			go s.acceptRemote(ctx, ln, tt, tr)
		}
	}
	return nil
}

func (s *session) acceptLocal(ctx context.Context, client *ssh.Client, ln net.Listener, t model.Tunnel, tr *tunRuntime) {
	defer ln.Close()
	rhost := t.RemoteHost
	if rhost == "" {
		rhost = "127.0.0.1"
	}
	addr := net.JoinHostPort(rhost, strconv.Itoa(t.RemotePort))
	for {
		local, err := ln.Accept()
		if err != nil {
			return
		}
		if ctx.Err() != nil {
			_ = local.Close()
			return
		}
		tr.conns.Add(1)
		go func() {
			defer tr.conns.Add(-1)
			remote, err := client.Dial("tcp", addr)
			if err != nil {
				_ = local.Close()
				s.mgr.emitLog(model.LogWarn, s.server.ID, t.ID, CodeRemoteUnreach, err.Error())
				return
			}
			pipeCount(local, remote, &s.bytesIn, &s.bytesOut)
		}()
	}
}

func (s *session) acceptDynamic(ctx context.Context, client *ssh.Client, ln net.Listener, tr *tunRuntime) {
	defer ln.Close()
	for {
		local, err := ln.Accept()
		if err != nil {
			return
		}
		if ctx.Err() != nil {
			_ = local.Close()
			return
		}
		tr.conns.Add(1)
		go func() {
			defer tr.conns.Add(-1)
			serveSOCKS5(local, func(network, addr string) (net.Conn, error) {
				return client.Dial(network, addr)
			})
		}()
	}
}

func (s *session) acceptRemote(ctx context.Context, ln net.Listener, t model.Tunnel, tr *tunRuntime) {
	defer ln.Close()
	bind := t.BindAddr
	if bind == "" {
		bind = "127.0.0.1"
	}
	lport := t.LocalPort
	if lport == 0 {
		lport = t.RemotePort
	}
	addr := net.JoinHostPort(bind, strconv.Itoa(lport))
	for {
		remote, err := ln.Accept()
		if err != nil {
			return
		}
		if ctx.Err() != nil {
			_ = remote.Close()
			return
		}
		tr.conns.Add(1)
		go func() {
			defer tr.conns.Add(-1)
			local, err := net.Dial("tcp", addr)
			if err != nil {
				_ = remote.Close()
				return
			}
			pipeCount(local, remote, &s.bytesIn, &s.bytesOut)
		}()
	}
}

func (s *session) keepalive(ctx context.Context, client *ssh.Client) {
	sec := s.server.KeepaliveSec
	if sec <= 0 {
		sec = s.mgr.defaultKeepalive()
	}
	if sec <= 0 {
		sec = 20
	}
	ticker := time.NewTicker(time.Duration(sec) * time.Second)
	defer ticker.Stop()
	fails := 0
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			start := time.Now()
			_, _, err := client.SendRequest("keepalive@openssh.com", true, nil)
			if err != nil {
				fails++
				if fails >= 2 {
					s.mgr.emitLog(model.LogWarn, s.server.ID, "", CodeKeepaliveTimeout, err.Error())
					_ = client.Close()
					return
				}
				continue
			}
			fails = 0
			s.mu.Lock()
			s.rtt = time.Since(start)
			s.mu.Unlock()
			s.mgr.pushSnapshot()
		}
	}
}

func (s *session) Wake() {
	s.mu.Lock()
	c := s.client
	s.mu.Unlock()
	if c != nil {
		s.mgr.emitLog(model.LogInfo, s.server.ID, "", CodeSleepWake, "系统唤醒，重建会话")
		_ = c.Close()
	}
}

func (s *session) Stop() {
	s.manual.Store(true)
	s.setStatus(model.StatusDisconnecting, "", "")
	s.mu.Lock()
	if s.cancel != nil {
		s.cancel()
	}
	c := s.client
	s.mu.Unlock()
	s.closeListeners()
	if c != nil {
		_ = c.Close()
	}
	s.setStatus(model.StatusIdle, "", "")
	s.mgr.emitLog(model.LogInfo, s.server.ID, "", "stopped", "已断开")
}

func (s *session) closeListeners() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, tr := range s.tunState {
		if tr != nil && tr.ln != nil {
			_ = tr.ln.Close()
			tr.ln = nil
			if tr.status == model.TunnelListening {
				tr.status = model.TunnelOff
			}
		}
	}
}

func (s *session) setStatus(st model.ServerStatus, code, msg string) {
	s.mu.Lock()
	s.status = st
	s.errCode = code
	s.errMsg = msg
	s.mu.Unlock()
	s.mgr.pushSnapshot()
}

func (s *session) setTun(id string, tr *tunRuntime) {
	s.mu.Lock()
	if s.tunState == nil {
		s.tunState = map[string]*tunRuntime{}
	}
	s.tunState[id] = tr
	s.mu.Unlock()
	s.mgr.pushSnapshot()
}

func (s *session) snapshot() model.ServerRuntime {
	s.mu.Lock()
	defer s.mu.Unlock()
	rt := model.ServerRuntime{
		ID:          s.server.ID,
		Status:      s.status,
		Error:       s.errMsg,
		ErrorCode:   s.errCode,
		RTTMs:       int(s.rtt / time.Millisecond),
		ConnectedAt: s.started,
		Attempt:     s.attempt,
	}
	for _, t := range s.tunnels {
		tr := s.tunState[t.ID]
		item := model.TunnelRuntime{ID: t.ID, Status: model.TunnelOff, LocalPort: t.LocalPort}
		if tr != nil {
			item.Status = tr.status
			item.LocalPort = tr.localPort
			item.Conns = int(tr.conns.Load())
			item.Error = tr.err
			item.Healthy = tr.healthy
		}
		item.BytesIn = s.bytesIn.Load()
		item.BytesOut = s.bytesOut.Load()
		rt.Tunnels = append(rt.Tunnels, item)
	}
	return rt
}
