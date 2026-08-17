package tunnel

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"io"
	"net"
	"testing"
	"time"

	gossh "github.com/gliderlabs/ssh"
	"golang.org/x/crypto/ssh"

	"portkeeper/internal/model"
	"portkeeper/internal/secret"
	"portkeeper/internal/sshx"
)

func TestLocalForwardEcho(t *testing.T) {
	echoLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer echoLn.Close()
	go func() {
		for {
			c, err := echoLn.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				_, _ = io.Copy(c, c)
			}(c)
		}
	}()
	echoPort := echoLn.Addr().(*net.TCPAddr).Port

	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}

	sshSrv := &gossh.Server{
		Handler: func(s gossh.Session) {},
		PasswordHandler: func(ctx gossh.Context, password string) bool {
			return true
		},
		LocalPortForwardingCallback: func(ctx gossh.Context, dhost string, dport uint32) bool {
			return true
		},
	}
	sshSrv.AddHostKey(signer)
	sshSrv.ChannelHandlers = map[string]gossh.ChannelHandler{
		"session":      gossh.DefaultSessionHandler,
		"direct-tcpip": gossh.DirectTCPIPHandler,
	}
	sshLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer sshLn.Close()
	go func() { _ = sshSrv.Serve(sshLn) }()
	defer sshSrv.Close()
	sshPort := sshLn.Addr().(*net.TCPAddr).Port

	hk, err := sshx.OpenKnownHosts(t.TempDir() + "/known_hosts")
	if err != nil {
		t.Fatal(err)
	}
	em := &testEmitter{}
	mgr := NewManager(secret.NewMemory(), hk, em, model.DefaultSettings())
	defer mgr.Close()

	srv := model.Server{
		ID: "t1", Name: "test", Host: "127.0.0.1", Port: sshPort, User: "test",
		Auth: model.Auth{Type: model.AuthPassword, Password: "x"},
		TimeoutSec: 8, KeepaliveSec: 2,
	}
	localPort := SuggestFreePort("127.0.0.1", 19000)
	tun := model.Tunnel{
		ID: "tun1", ServerID: "t1", Name: "echo", Type: model.TunnelLocal, Enabled: true,
		BindAddr: "127.0.0.1", LocalPort: localPort, RemoteHost: "127.0.0.1", RemotePort: echoPort,
	}
	if err := mgr.Start(context.Background(), srv, []model.Tunnel{tun}, nil); err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(8 * time.Second)
	var gotPort int
	for time.Now().Before(deadline) {
		snap := mgr.Snapshot()
		for _, s := range snap.Servers {
			if s.Status == model.StatusConnected && len(s.Tunnels) > 0 && s.Tunnels[0].Status == model.TunnelListening {
				gotPort = s.Tunnels[0].LocalPort
				break
			}
			if s.Status == model.StatusFailed {
				t.Fatalf("failed: %s %s", s.ErrorCode, s.Error)
			}
		}
		if gotPort > 0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if gotPort == 0 {
		t.Fatalf("tunnel not listening, logs=%v snap=%+v", em.logs, mgr.Snapshot())
	}

	c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", gotPort), 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_, _ = c.Write([]byte("ping"))
	buf := make([]byte, 4)
	_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, err := io.ReadFull(c, buf); err != nil {
		t.Fatal(err)
	}
	if string(buf) != "ping" {
		t.Fatalf("got %q", buf)
	}
}

type testEmitter struct {
	logs []model.LogEvent
}

func (t *testEmitter) EmitSnapshot(s model.RuntimeSnapshot) {}
func (t *testEmitter) EmitLog(e model.LogEvent)            { t.logs = append(t.logs, e) }
func (t *testEmitter) EmitToast(title, body, level string) {}
func (t *testEmitter) RequestHostKey(p model.HostKeyPrompt) (bool, error) {
	return true, nil
}
