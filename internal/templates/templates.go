package templates

import "portkeeper/internal/model"

type Spec struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	LocalPort  int    `json:"localPort"`
	RemoteHost string `json:"remoteHost"`
	RemotePort int    `json:"remotePort"`
	LaunchKind string `json:"launchKind"`
	LaunchURL  string `json:"launchUrl"`
}

func All() []Spec {
	return []Spec{
		{ID: "mysql", Name: "MySQL 3306", Type: "local", LocalPort: 13306, RemoteHost: "127.0.0.1", RemotePort: 3306},
		{ID: "redis", Name: "Redis 6379", Type: "local", LocalPort: 16379, RemoteHost: "127.0.0.1", RemotePort: 6379},
		{ID: "postgres", Name: "Postgres 5432", Type: "local", LocalPort: 15432, RemoteHost: "127.0.0.1", RemotePort: 5432},
		{ID: "rdp", Name: "RDP 3389", Type: "local", LocalPort: 13389, RemoteHost: "127.0.0.1", RemotePort: 3389, LaunchKind: "command", LaunchURL: "mstsc"},
		{ID: "http", Name: "HTTP 80", Type: "local", LocalPort: 18080, RemoteHost: "127.0.0.1", RemotePort: 80, LaunchKind: "browser", LaunchURL: "http://127.0.0.1:18080"},
		{ID: "https", Name: "HTTPS 443", Type: "local", LocalPort: 18443, RemoteHost: "127.0.0.1", RemotePort: 443, LaunchKind: "browser", LaunchURL: "https://127.0.0.1:18443"},
		{ID: "k8s", Name: "K8s API 6443", Type: "local", LocalPort: 16443, RemoteHost: "127.0.0.1", RemotePort: 6443},
		{ID: "socks", Name: "SOCKS5 1080", Type: "dynamic", LocalPort: 1080},
	}
}

func Apply(serverID string, spec Spec) model.Tunnel {
	t := model.Tunnel{
		ServerID:   serverID,
		Name:       spec.Name,
		Type:       model.TunnelType(spec.Type),
		Enabled:    true,
		BindAddr:   "127.0.0.1",
		LocalPort:  spec.LocalPort,
		RemoteHost: spec.RemoteHost,
		RemotePort: spec.RemotePort,
		Launch:     model.Launch{Kind: spec.LaunchKind, URLOrCmd: spec.LaunchURL},
	}
	if t.Type == "" {
		t.Type = model.TunnelLocal
	}
	return t
}
