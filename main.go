package main

import (
	"context"
	"embed"
	"log"
	"os"
	"runtime"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"portkeeper/internal/singleinstance"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIcon []byte

//go:embed build/windows/icon.ico
var trayIconWin []byte

func main() {
	if runtime.GOOS == "linux" {
		if os.Getenv("WEBKIT_DISABLE_COMPOSITING_MODE") == "" {
			_ = os.Setenv("WEBKIT_DISABLE_COMPOSITING_MODE", "1")
		}
	}

	app := NewApp()

	lock, err := singleinstance.Acquire(func() {
		app.ShowMainWindow()
	})
	if err != nil {
		log.Println("PortKeeper already running; activating existing window")
		os.Exit(0)
	}
	defer lock.Close()

	startTray(app)

	err = wails.Run(&options.App{
		Title:             "PortKeeper",
		Width:             1280,
		Height:            800,
		MinWidth:          960,
		MinHeight:         600,
		Frameless:         false,
		HideWindowOnClose: true,
		BackgroundColour:  &options.RGBA{R: 13, G: 15, B: 13, A: 255},
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup: func(ctx context.Context) {
			app.startup(ctx)
			startLinuxTray(app)
		},
		OnShutdown:    app.shutdown,
		OnBeforeClose: app.beforeClose,
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
		},
		Linux: &linux.Options{
			Icon:             appIcon,
			ProgramName:      "portkeeper",
			WebviewGpuPolicy: linux.WebviewGpuPolicyNever,
		},
	})
	if err != nil {
		log.Println("Error:", err.Error())
		os.Exit(1)
	}
}
