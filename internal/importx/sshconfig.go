package importx

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"portkeeper/internal/idutil"
	"portkeeper/internal/model"
)

func ParseSSHConfig(content string) (model.ImportResult, error) {
	type hostBlk struct {
		name     string
		hostname string
		user     string
		port     int
		identity string
		jumps    string
		locals   []string
		remotes  []string
		dynamics []string
	}
	var blocks []*hostBlk
	var cur *hostBlk
	sc := bufio.NewScanner(strings.NewReader(content))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		key, val := strings.ToLower(fields[0]), strings.Join(fields[1:], " ")
		if key == "host" {
			name := fields[1]
			if strings.ContainsAny(name, "*?!") {
				cur = nil
				continue
			}
			cur = &hostBlk{name: name, port: 22}
			blocks = append(blocks, cur)
			continue
		}
		if cur == nil {
			continue
		}
		switch key {
		case "hostname":
			cur.hostname = val
		case "user":
			cur.user = val
		case "port":
			cur.port, _ = strconv.Atoi(val)
		case "identityfile":
			cur.identity = expandHome(val)
		case "proxyjump":
			cur.jumps = val
		case "localforward":
			cur.locals = append(cur.locals, val)
		case "remoteforward":
			cur.remotes = append(cur.remotes, val)
		case "dynamicforward":
			cur.dynamics = append(cur.dynamics, val)
		}
	}
	var servers []model.Server
	var tunnels []model.Tunnel
	now := time.Now()
	for _, b := range blocks {
		host := b.hostname
		if host == "" {
			host = b.name
		}
		srv := model.Server{
			ID: idutil.New("srv"), Name: b.name, Host: host, Port: b.port, User: b.user,
			Auth: model.Auth{Type: model.AuthKey, KeyPath: b.identity},
			KeepaliveSec: 20, TimeoutSec: 15, CreatedAt: now, UpdatedAt: now,
		}
		if srv.User == "" {
			srv.User = "root"
		}
		if srv.Port == 0 {
			srv.Port = 22
		}
		servers = append(servers, srv)
		for _, spec := range b.locals {
			spec = strings.ReplaceAll(spec, " ", ":")
			if t, err := parseForward(srv.ID, model.TunnelLocal, spec); err == nil {
				tunnels = append(tunnels, t)
			}
		}
		for _, spec := range b.remotes {
			spec = strings.ReplaceAll(spec, " ", ":")
			if t, err := parseForward(srv.ID, model.TunnelRemote, spec); err == nil {
				tunnels = append(tunnels, t)
			}
		}
		for _, spec := range b.dynamics {
			port, bind := parseDynamic(strings.ReplaceAll(spec, " ", ":"))
			tunnels = append(tunnels, model.Tunnel{
				ID: idutil.New("tun"), ServerID: srv.ID, Name: "SOCKS5",
				Type: model.TunnelDynamic, Enabled: true, BindAddr: bind, LocalPort: port,
			})
		}
	}
	return model.ImportResult{
		Servers: servers, Tunnels: tunnels,
		Message: fmt.Sprintf("imported %d hosts", len(servers)),
	}, nil
}

func ParseSSHConfigFile(path string) (model.ImportResult, error) {
	b, err := os.ReadFile(expandHome(path))
	if err != nil {
		return model.ImportResult{}, err
	}
	return ParseSSHConfig(string(b))
}

func expandHome(p string) string {
	if strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			return home + p[1:]
		}
	}
	return p
}

func ExportSSHCommand(srv model.Server, tunnels []model.Tunnel, jumps []model.Server) string {
	var b strings.Builder
	b.WriteString("ssh")
	if srv.Port != 0 && srv.Port != 22 {
		fmt.Fprintf(&b, " -p %d", srv.Port)
	}
	if srv.Auth.Type == model.AuthKey && srv.Auth.KeyPath != "" {
		fmt.Fprintf(&b, " -i %s", srv.Auth.KeyPath)
	}
	if len(jumps) > 0 {
		parts := make([]string, 0, len(jumps))
		for _, j := range jumps {
			u := j.User
			if u == "" {
				u = "root"
			}
			if j.Port != 0 && j.Port != 22 {
				parts = append(parts, fmt.Sprintf("%s@%s:%d", u, j.Host, j.Port))
			} else {
				parts = append(parts, fmt.Sprintf("%s@%s", u, j.Host))
			}
		}
		fmt.Fprintf(&b, " -J %s", strings.Join(parts, ","))
	}
	for _, t := range tunnels {
		if !t.Enabled {
			continue
		}
		bind := t.BindAddr
		if bind == "" {
			bind = "127.0.0.1"
		}
		switch t.Type {
		case model.TunnelLocal, "":
			rh := t.RemoteHost
			if rh == "" {
				rh = "127.0.0.1"
			}
			fmt.Fprintf(&b, " -L %s:%d:%s:%d", bind, t.LocalPort, rh, t.RemotePort)
		case model.TunnelRemote:
			rh := t.RemoteHost
			if rh == "" {
				rh = "0.0.0.0"
			}
			fmt.Fprintf(&b, " -R %s:%d:%s:%d", rh, t.RemotePort, bind, t.LocalPort)
		case model.TunnelDynamic:
			fmt.Fprintf(&b, " -D %s:%d", bind, t.LocalPort)
		}
	}
	user := srv.User
	if user == "" {
		user = "root"
	}
	fmt.Fprintf(&b, " %s@%s", user, srv.Host)
	return b.String()
}
