package tunnel

import (
	"net"
	"net/http"
	"strconv"
	"time"

	"portkeeper/internal/model"
)

func (s *session) healthLoop(t model.Tunnel, tr *tunRuntime) {
	if !t.Health.Enabled || tr == nil {
		return
	}
	iv := time.Duration(t.Health.Interval) * time.Second
	if iv <= 0 {
		iv = 15 * time.Second
	}
	to := time.Duration(t.Health.Timeout) * time.Second
	if to <= 0 {
		to = 3 * time.Second
	}
	ticker := time.NewTicker(iv)
	defer ticker.Stop()
	for range ticker.C {
		s.mu.Lock()
		st := s.status
		port := tr.localPort
		bind := t.BindAddr
		s.mu.Unlock()
		if st != model.StatusConnected || port <= 0 {
			continue
		}
		if bind == "" {
			bind = "127.0.0.1"
		}
		ok := probe(t.Health.Kind, bind, port, t.Health.HTTPPath, to)
		s.mu.Lock()
		tr.healthy = &ok
		s.mu.Unlock()
		s.mgr.pushSnapshot()
	}
}

func probe(kind, bind string, port int, path string, timeout time.Duration) bool {
	addr := net.JoinHostPort(bind, strconv.Itoa(port))
	if kind == "http" {
		if path == "" {
			path = "/"
		}
		c := &http.Client{Timeout: timeout}
		resp, err := c.Get("http://" + addr + path)
		if err != nil {
			return false
		}
		_ = resp.Body.Close()
		return resp.StatusCode < 500
	}
	c, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return false
	}
	_ = c.Close()
	return true
}
