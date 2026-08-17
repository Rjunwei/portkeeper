package importx

import (
	"strings"
	"testing"

	"portkeeper/internal/model"
)

func TestParseSSHCommand(t *testing.T) {
	res, err := ParseSSHCommand("ssh -L 13306:127.0.0.1:3306 -L 16379:127.0.0.1:6379 -J bastion -p 2222 root@10.0.1.12")
	if err != nil {
		t.Fatal(err)
	}
	if res.Servers[0].Host != "10.0.1.12" || res.Servers[0].Port != 2222 || res.Servers[0].User != "root" {
		t.Fatalf("%+v", res.Servers[0])
	}
	if len(res.Tunnels) != 2 {
		t.Fatalf("tunnels %d", len(res.Tunnels))
	}
	if res.Tunnels[0].LocalPort != 13306 || res.Tunnels[0].RemotePort != 3306 {
		t.Fatalf("%+v", res.Tunnels[0])
	}
}

func TestParseSSHConfig(t *testing.T) {
	raw := `
Host prod
  HostName 10.0.1.12
  User ubuntu
  Port 22
  IdentityFile ~/.ssh/id_ed25519
  LocalForward 13306 127.0.0.1:3306
  DynamicForward 1080
`
	res, err := ParseSSHConfig(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Servers) != 1 || res.Servers[0].Host != "10.0.1.12" || res.Servers[0].User != "ubuntu" {
		t.Fatalf("%+v", res.Servers)
	}
	if len(res.Tunnels) != 2 {
		t.Fatalf("tunnels %+v", res.Tunnels)
	}
}

func TestExportSSHCommand(t *testing.T) {
	srv := model.Server{Host: "10.0.1.12", Port: 22, User: "root", Auth: model.Auth{Type: model.AuthKey, KeyPath: "/tmp/k"}}
	tuns := []model.Tunnel{{
		Type: model.TunnelLocal, Enabled: true, BindAddr: "127.0.0.1", LocalPort: 13306, RemoteHost: "127.0.0.1", RemotePort: 3306,
	}}
	cmd := ExportSSHCommand(srv, tuns, nil)
	if !strings.Contains(cmd, "-L 127.0.0.1:13306:127.0.0.1:3306") || !strings.Contains(cmd, "root@10.0.1.12") {
		t.Fatal(cmd)
	}
}
