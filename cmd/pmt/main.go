package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"portkeeper/internal/importx"
	"portkeeper/internal/model"
	"portkeeper/internal/secret"
	"portkeeper/internal/service"
	"portkeeper/internal/sshx"
	"portkeeper/internal/store"
	"portkeeper/internal/update"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}
	st, err := store.Open("")
	if err != nil {
		fatal(err)
	}
	hk, _ := sshx.OpenKnownHosts("")
	svc := service.New(st, secret.NewKeyring(), hk, cliUI{})
	defer svc.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	switch os.Args[1] {
	case "list":
		cfg := svc.GetConfig()
		for _, s := range cfg.Servers {
			fmt.Printf("%s\t%s\t%s@%s:%d\n", s.ID, s.Name, s.User, s.Host, s.Port)
		}
	case "start":
		need(3)
		if err := svc.StartServer(ctx, os.Args[2]); err != nil {
			fatal(err)
		}
		wait(ctx, svc)
	case "stop":
		need(3)
		if err := svc.StopServer(os.Args[2]); err != nil {
			fatal(err)
		}
	case "start-all":
		if err := svc.StartAll(ctx); err != nil {
			fatal(err)
		}
		wait(ctx, svc)
	case "stop-all":
		_ = svc.StopAll()
	case "export-ssh":
		need(3)
		fmt.Println(svc.ExportSshCommand(os.Args[2]))
	case "import-ssh":
		need(3)
		res, err := svc.ImportSshCommand(strings.Join(os.Args[2:], " "))
		if err != nil {
			fatal(err)
		}
		fmt.Println(res.Message)
	case "import-config":
		need(3)
		b, err := os.ReadFile(os.Args[2])
		if err != nil {
			fatal(err)
		}
		res, err := importx.ParseSSHConfig(string(b))
		if err != nil {
			fatal(err)
		}
		for _, s := range res.Servers {
			_, _ = svc.SaveServer(s)
		}
		for _, tun := range res.Tunnels {
			_, _ = svc.SaveTunnel(tun)
		}
		fmt.Println(res.Message)
	case "scene":
		need(3)
		if err := svc.ApplyScene(ctx, os.Args[2]); err != nil {
			fatal(err)
		}
		wait(ctx, svc)
	case "version":
		fmt.Println(update.Version)
	default:
		usage()
		os.Exit(1)
	}
}

func wait(ctx context.Context, svc *service.Service) {
	fmt.Println("tunnels running, Ctrl+C to stop")
	<-ctx.Done()
	_ = svc.StopAll()
	time.Sleep(200 * time.Millisecond)
}

func need(n int) {
	if len(os.Args) < n {
		usage()
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `pmt — PortKeeper CLI (v%s)

  pmt list
  pmt start <serverId>
  pmt stop <serverId>
  pmt start-all
  pmt stop-all
  pmt scene <sceneId>
  pmt export-ssh <serverId>
  pmt import-ssh <ssh command...>
  pmt import-config <ssh_config file>
  pmt version
`, update.Version)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

type cliUI struct{}

func (cliUI) EmitSnapshot(s model.RuntimeSnapshot) {}
func (cliUI) EmitLog(e model.LogEvent) {
	fmt.Printf("%s  %s  %s  %s\n", e.TS.Format("15:04:05"), e.Code, e.ServerID, e.Message)
}
func (cliUI) EmitToast(title, body, level string) {}
func (cliUI) EmitHostKey(p model.HostKeyPrompt) {
	fmt.Printf("host key %s %s %s (auto-accept in CLI if already trusted)\n", p.Host, p.Algo, p.Fingerprint)
}
