package importx

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"portkeeper/internal/idutil"
	"portkeeper/internal/model"
)

func ParseSSHCommand(cmd string) (model.ImportResult, error) {
	fields := splitArgs(strings.TrimSpace(cmd))
	if len(fields) == 0 {
		return model.ImportResult{}, fmt.Errorf("empty command")
	}
	if fields[0] == "ssh" {
		fields = fields[1:]
	}
	srv := model.Server{
		ID:           idutil.New("srv"),
		Port:         22,
		Auth:         model.Auth{Type: model.AuthKey},
		KeepaliveSec: 20,
		TimeoutSec:   15,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	var tunnels []model.Tunnel
	var jumps []string
	for i := 0; i < len(fields); i++ {
		f := fields[i]
		switch f {
		case "-p":
			i++
			if i < len(fields) {
				srv.Port, _ = strconv.Atoi(fields[i])
			}
		case "-l":
			i++
			if i < len(fields) {
				srv.User = fields[i]
			}
		case "-i":
			i++
			if i < len(fields) {
				srv.Auth.Type = model.AuthKey
				srv.Auth.KeyPath = fields[i]
			}
		case "-J":
			i++
			if i < len(fields) {
				jumps = strings.Split(fields[i], ",")
			}
		case "-L":
			i++
			if i < len(fields) {
				if t, err := parseForward(srv.ID, model.TunnelLocal, fields[i]); err == nil {
					tunnels = append(tunnels, t)
				}
			}
		case "-R":
			i++
			if i < len(fields) {
				if t, err := parseForward(srv.ID, model.TunnelRemote, fields[i]); err == nil {
					tunnels = append(tunnels, t)
				}
			}
		case "-D":
			i++
			if i < len(fields) {
				port, bind := parseDynamic(fields[i])
				tunnels = append(tunnels, model.Tunnel{
					ID: idutil.New("tun"), ServerID: srv.ID, Name: "SOCKS5",
					Type: model.TunnelDynamic, Enabled: true, BindAddr: bind, LocalPort: port,
				})
			}
		default:
			if strings.HasPrefix(f, "-") {
				continue
			}
			user, host := splitUserHost(f)
			if user != "" {
				srv.User = user
			}
			if host != "" {
				srv.Host = host
			}
		}
	}
	if srv.Host == "" {
		return model.ImportResult{}, fmt.Errorf("missing host")
	}
	if srv.Name == "" {
		srv.Name = srv.Host
	}
	if srv.User == "" {
		srv.User = "root"
	}
	_ = jumps
	return model.ImportResult{
		Servers: []model.Server{srv},
		Tunnels: tunnels,
		Message: fmt.Sprintf("parsed %s with %d tunnels", srv.Host, len(tunnels)),
	}, nil
}

func parseForward(serverID string, typ model.TunnelType, spec string) (model.Tunnel, error) {
	parts := strings.Split(spec, ":")
	t := model.Tunnel{ID: idutil.New("tun"), ServerID: serverID, Type: typ, Enabled: true, BindAddr: "127.0.0.1"}
	switch len(parts) {
	case 2:
		lp, _ := strconv.Atoi(parts[0])
		rp, _ := strconv.Atoi(parts[1])
		t.LocalPort, t.RemoteHost, t.RemotePort = lp, "127.0.0.1", rp
	case 3:
		lp, _ := strconv.Atoi(parts[0])
		rp, _ := strconv.Atoi(parts[2])
		t.LocalPort, t.RemoteHost, t.RemotePort = lp, parts[1], rp
	case 4:
		if p, err := strconv.Atoi(parts[0]); err == nil && p > 0 && p < 65536 && !strings.Contains(parts[0], ".") {
			t.LocalPort = p
			t.RemoteHost = parts[1]
			t.RemotePort, _ = strconv.Atoi(parts[2])
			// unusual
		} else {
			t.BindAddr = parts[0]
			t.LocalPort, _ = strconv.Atoi(parts[1])
			t.RemoteHost = parts[2]
			t.RemotePort, _ = strconv.Atoi(parts[3])
		}
	default:
		return t, fmt.Errorf("bad forward spec %s", spec)
	}
	if t.RemoteHost == "" {
		t.RemoteHost = "127.0.0.1"
	}
	t.Name = fmt.Sprintf("%d → %s:%d", t.LocalPort, t.RemoteHost, t.RemotePort)
	return t, nil
}

func parseDynamic(spec string) (int, string) {
	if strings.Contains(spec, ":") {
		parts := strings.Split(spec, ":")
		if len(parts) >= 2 {
			p, _ := strconv.Atoi(parts[len(parts)-1])
			return p, strings.Join(parts[:len(parts)-1], ":")
		}
	}
	p, _ := strconv.Atoi(spec)
	return p, "127.0.0.1"
}

func splitUserHost(s string) (user, host string) {
	if i := strings.LastIndex(s, "@"); i >= 0 {
		return s[:i], s[i+1:]
	}
	return "", s
}

func splitArgs(s string) []string {
	var out []string
	var cur strings.Builder
	quote := byte(0)
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == quote {
				quote = 0
				continue
			}
			cur.WriteByte(c)
			continue
		}
		if c == '\'' || c == '"' {
			quote = c
			continue
		}
		if c == ' ' || c == '\t' {
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
			continue
		}
		cur.WriteByte(c)
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}
