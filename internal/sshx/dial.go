package sshx

import (
	"context"
	"fmt"
	"net"
	"time"

	"golang.org/x/crypto/ssh"

	"portkeeper/internal/model"
	"portkeeper/internal/secret"
)

func Dial(ctx context.Context, target model.Server, jumps []model.Server, secrets secret.Store, hk ssh.HostKeyCallback) (*ssh.Client, error) {
	timeout := time.Duration(target.TimeoutSec) * time.Second
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	chain := append([]model.Server{}, jumps...)
	chain = append(chain, target)

	var client *ssh.Client
	for i, hop := range chain {
		cfg, err := ClientConfig(hop, secrets, wrapHostKey(hk, hop), timeout)
		if err != nil {
			if client != nil {
				_ = client.Close()
			}
			return nil, err
		}
		addr := Addr(hop.Host, hop.Port)
		var conn net.Conn
		if client == nil {
			d := net.Dialer{Timeout: timeout}
			conn, err = d.DialContext(ctx, "tcp", addr)
		} else {
			conn, err = client.Dial("tcp", addr)
		}
		if err != nil {
			if client != nil {
				_ = client.Close()
			}
			return nil, fmt.Errorf("dial %s: %w", addr, err)
		}
		_ = conn.SetDeadline(time.Now().Add(timeout))
		cc, chans, reqs, err := ssh.NewClientConn(conn, addr, cfg)
		if err != nil {
			_ = conn.Close()
			if client != nil {
				_ = client.Close()
			}
			return nil, fmt.Errorf("ssh handshake %s: %w", hop.Name, classifyAuth(err))
		}
		_ = conn.SetDeadline(time.Time{})
		next := ssh.NewClient(cc, chans, reqs)
		if client != nil && i > 0 {
			// keep jump clients open; closing the first would tear down the chain
		}
		client = next
		select {
		case <-ctx.Done():
			_ = client.Close()
			return nil, ctx.Err()
		default:
		}
	}
	return client, nil
}

func wrapHostKey(hk ssh.HostKeyCallback, hop model.Server) ssh.HostKeyCallback {
	if hk == nil {
		return ssh.InsecureIgnoreHostKey()
	}
	return hk
}

func classifyAuth(err error) error {
	if err == nil {
		return nil
	}
	s := err.Error()
	if containsAny(s, "unable to authenticate", "no supported methods remain", "permission denied") {
		return fmt.Errorf("auth_failed: %w", err)
	}
	if containsAny(s, "hostkey_changed") {
		return fmt.Errorf("hostkey_changed: %w", err)
	}
	if containsAny(s, "hostkey_unknown") {
		return fmt.Errorf("hostkey_unknown: %w", err)
	}
	return err
}

func containsAny(s string, parts ...string) bool {
	for _, p := range parts {
		if len(p) > 0 && containsFold(s, p) {
			return true
		}
	}
	return false
}

func containsFold(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 ||
		stringIndex(toLower(s), toLower(sub)) >= 0)
}

func toLower(s string) string {
	b := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		b[i] = c
	}
	return string(b)
}

func stringIndex(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
