package sshx

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"portkeeper/internal/model"
)

type ConfirmFunc func(p model.HostKeyPrompt) (bool, error)

type HostKeys struct {
	mu    sync.Mutex
	path  string
	hosts map[string]knownHostEntry
}

type knownHostEntry struct {
	Host string
	Algo string
	Key  ssh.PublicKey
	Line string
}

func DefaultKnownHostsPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if runtime.GOOS == "windows" {
		return filepath.Join(home, ".ssh", "known_hosts"), nil
	}
	return filepath.Join(home, ".ssh", "known_hosts"), nil
}

func OpenKnownHosts(path string) (*HostKeys, error) {
	if path == "" {
		p, err := DefaultKnownHostsPath()
		if err != nil {
			return nil, err
		}
		path = p
	}
	hk := &HostKeys{path: path, hosts: map[string]knownHostEntry{}}
	_ = hk.reload()
	return hk, nil
}

func (h *HostKeys) Path() string { return h.path }

func (h *HostKeys) reload() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.hosts = map[string]knownHostEntry{}
	b, err := os.ReadFile(h.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "@") {
			continue
		}
		_, hosts, key, _, _, err := ssh.ParseKnownHosts([]byte(line))
		if err != nil || key == nil {
			continue
		}
		for _, host := range hosts {
			h.hosts[host+"|"+key.Type()] = knownHostEntry{Host: host, Algo: key.Type(), Key: key, Line: line}
		}
	}
	return nil
}

func (h *HostKeys) List() []model.KnownHost {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]model.KnownHost, 0, len(h.hosts))
	seen := map[string]bool{}
	for _, e := range h.hosts {
		fp := ssh.FingerprintSHA256(e.Key)
		id := e.Host + "|" + fp
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, model.KnownHost{Host: e.Host, Algo: e.Algo, Fingerprint: fp})
	}
	return out
}

func (h *HostKeys) Delete(host string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	b, err := os.ReadFile(h.path)
	if err != nil {
		return err
	}
	var keep []string
	for _, line := range strings.Split(string(b), "\n") {
		trim := strings.TrimSpace(line)
		if trim == "" || strings.HasPrefix(trim, "#") {
			keep = append(keep, line)
			continue
		}
		_, hosts, _, _, _, err := ssh.ParseKnownHosts([]byte(trim))
		if err != nil {
			keep = append(keep, line)
			continue
		}
		drop := false
		for _, hh := range hosts {
			if hh == host || strings.Contains(hh, host) {
				drop = true
				break
			}
		}
		if !drop {
			keep = append(keep, line)
		}
	}
	if err := os.MkdirAll(filepath.Dir(h.path), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(h.path, []byte(strings.Join(keep, "\n")+"\n"), 0o600); err != nil {
		return err
	}
	h.hosts = map[string]knownHostEntry{}
	for _, line := range keep {
		trim := strings.TrimSpace(line)
		if trim == "" || strings.HasPrefix(trim, "#") || strings.HasPrefix(trim, "@") {
			continue
		}
		_, hosts, key, _, _, err := ssh.ParseKnownHosts([]byte(trim))
		if err != nil || key == nil {
			continue
		}
		for _, hh := range hosts {
			h.hosts[hh+"|"+key.Type()] = knownHostEntry{Host: hh, Algo: key.Type(), Key: key, Line: trim}
		}
	}
	return nil
}

func (h *HostKeys) Callback(serverID, host string, port int, confirm ConfirmFunc) ssh.HostKeyCallback {
	return func(hostname string, remote net.Addr, key ssh.PublicKey) error {
		fp := ssh.FingerprintSHA256(key)
		addr := knownhosts.Normalize(hostname)
		h.mu.Lock()
		existing, ok := h.hosts[hostKeyIndex(addr, key.Type())]
		if !ok {
			// also try host without port
			plain := stripPort(addr)
			existing, ok = h.hosts[hostKeyIndex(plain, key.Type())]
		}
		h.mu.Unlock()
		if ok {
			if bytesEqual(existing.Key.Marshal(), key.Marshal()) {
				return nil
			}
			if confirm == nil {
				return fmt.Errorf("hostkey_changed")
			}
			ok2, err := confirm(model.HostKeyPrompt{
				ServerID: serverID, Host: host, Port: port, Algo: key.Type(), Fingerprint: fp, Changed: true,
			})
			if err != nil {
				return err
			}
			if !ok2 {
				return fmt.Errorf("hostkey_changed")
			}
			return h.Append(addr, key)
		}
		if confirm == nil {
			return h.Append(addr, key)
		}
		ok2, err := confirm(model.HostKeyPrompt{
			ServerID: serverID, Host: host, Port: port, Algo: key.Type(), Fingerprint: fp, Changed: false,
		})
		if err != nil {
			return err
		}
		if !ok2 {
			return fmt.Errorf("hostkey_unknown")
		}
		return h.Append(addr, key)
	}
}

func (h *HostKeys) Append(host string, key ssh.PublicKey) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(h.path), 0o700); err != nil {
		return err
	}
	line := knownhosts.Line([]string{host}, key)
	f, err := os.OpenFile(h.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.WriteString(line + "\n"); err != nil {
		return err
	}
	h.hosts[hostKeyIndex(host, key.Type())] = knownHostEntry{Host: host, Algo: key.Type(), Key: key, Line: line}
	return nil
}

func Fingerprint(key ssh.PublicKey) string {
	return ssh.FingerprintSHA256(key)
}

func EncodeKey(key ssh.PublicKey) string {
	return key.Type() + " " + base64.StdEncoding.EncodeToString(key.Marshal())
}

func hostKeyIndex(host, algo string) string { return host + "|" + algo }

func stripPort(host string) string {
	h, _, err := net.SplitHostPort(host)
	if err != nil {
		return host
	}
	return h
}

func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
