//go:build systray

package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"

	"github.com/getlantern/systray"

	"portkeeper/internal/model"
)

// startTray starts the Windows tray loop. On Linux, Wails owns gtk_main;
// calling systray.Run() here double-inits GTK and SIGSEGVs at gtk_init_check.
func startTray(app *App) {
	if runtime.GOOS == "linux" {
		return
	}
	go systray.Run(func() { onTrayReady(app) }, func() {})
}

// startLinuxTray registers an AppIndicator after Wails has initialized GTK.
func startLinuxTray(app *App) {
	if runtime.GOOS != "linux" {
		return
	}
	systray.Register(func() { onTrayReady(app) }, func() {})
}

func onTrayReady(app *App) {
	if icon := trayIconBytes(); len(icon) > 0 {
		systray.SetIcon(icon)
	}
	systray.SetTitle("PK")
	systray.SetTooltip("PortKeeper")
	mOpen := systray.AddMenuItem("打开配线板", "Show window")
	mAll := systray.AddMenuItem("全部连接", "")
	mStop := systray.AddMenuItem("全部断开", "")
	systray.AddSeparator()
	mServers := systray.AddMenuItem("服务器", "")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("退出", "")

	var mu sync.Mutex
	items := map[string]*systray.MenuItem{}

	refresh := func() {
		if app.svc == nil {
			return
		}
		cfg := app.GetConfig()
		snap := app.GetSnapshot()
		st := map[string]model.ServerStatus{}
		for _, s := range snap.Servers {
			st[s.ID] = s.Status
		}
		mu.Lock()
		defer mu.Unlock()
		for _, srv := range cfg.Servers {
			it, ok := items[srv.ID]
			if !ok {
				it = mServers.AddSubMenuItem(srv.Name, "")
				items[srv.ID] = it
				id := srv.ID
				go func(mi *systray.MenuItem, serverID string) {
					for range mi.ClickedCh {
						snap := app.GetSnapshot()
						running := false
						for _, s := range snap.Servers {
							if s.ID == serverID && (s.Status == model.StatusConnected || s.Status == model.StatusConnecting || s.Status == model.StatusReconnecting) {
								running = true
							}
						}
						if running {
							_ = app.StopServer(serverID)
						} else {
							_ = app.StartServer(serverID)
						}
					}
				}(it, id)
			}
			label := srv.Name
			if s, ok := st[srv.ID]; ok && s != "" {
				label = fmt.Sprintf("%s  [%s]", srv.Name, s)
			}
			it.SetTitle(label)
		}
	}

	go func() {
		t := time.NewTicker(3 * time.Second)
		defer t.Stop()
		for range t.C {
			refresh()
		}
	}()
	go refresh()

	go func() {
		for {
			select {
			case <-mOpen.ClickedCh:
				app.ShowMainWindow()
			case <-mAll.ClickedCh:
				_ = app.StartAll()
			case <-mStop.ClickedCh:
				_ = app.StopAll()
			case <-mQuit.ClickedCh:
				app.QuitApp()
				systray.Quit()
				return
			}
		}
	}()
}

func trayIconBytes() []byte {
	if runtime.GOOS == "windows" && len(trayIconWin) > 0 {
		return trayIconWin
	}
	return appIcon
}
