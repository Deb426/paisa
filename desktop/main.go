package main

import (
	_ "embed"
	"fmt"
	"os"

	"github.com/ananthakumaran/paisa/cmd"
	"github.com/ananthakumaran/paisa/desktop/logger"
	"github.com/ananthakumaran/paisa/internal/server"
	"github.com/ananthakumaran/paisa/internal/tray"
	"github.com/ananthakumaran/paisa/internal/version"
	"github.com/shopspring/decimal"
	log "github.com/sirupsen/logrus"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
)

//go:embed build/appicon.png
var icon []byte

func main() {
	decimal.MarshalJSONWithoutQuotes = true
	// https://github.com/wailsapp/wails/issues/2977
	linuxGpuPolicy := linux.WebviewGpuPolicyNever

	if gpuPolicyConfig := os.Getenv("PAISA_GPU_POLICY"); gpuPolicyConfig != "" {
		if gpuPolicyConfig == "always" {
			linuxGpuPolicy = linux.WebviewGpuPolicyAlways
		} else if gpuPolicyConfig == "never" {
			linuxGpuPolicy = linux.WebviewGpuPolicyNever
		} else if gpuPolicyConfig == "ondemand" {
			linuxGpuPolicy = linux.WebviewGpuPolicyOnDemand
		} else {
			log.Warnf("Unknown gpuPolicy: %s", gpuPolicyConfig)
		}
	}

	app := NewApp()
	webRouter, idleSync := server.Build(&app.db, false)
	app.idleSync = idleSync
	webHandler := webRouter.Handler()
	app.setWebHandler(webHandler)

	cmd.InitLogger(true, &logger.Hook{
		Ctx: &app.ctx,
		LogLevels: []log.Level{
			log.PanicLevel,
			log.FatalLevel,
		},
	})
	registerTray(app)
	var instanceLock *options.SingleInstanceLock
	if tray.Supported() {
		instanceLock = &options.SingleInstanceLock{
			UniqueId: "fyi.paisa.desktop.3f1802bb-e7ca-4678-a840-0d5cb5d2b935",
			OnSecondInstanceLaunch: func(data options.SecondInstanceData) {
				app.secondInstanceLaunched(data.Args)
			},
		}
	}
	err := wails.Run(&options.App{
		Title: "Paisa",
		AssetServer: &assetserver.Options{
			Handler: webHandler,
		},
		BackgroundColour: &options.RGBA{R: 250, G: 250, B: 250, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		OnBeforeClose:    app.beforeClose,
		Bind: []interface{}{
			app,
		},
		WindowStartState:         options.Maximised,
		StartHidden:              isMinimizedLaunch(),
		SingleInstanceLock:       instanceLock,
		EnableDefaultContextMenu: true,
		Logger:                   &logger.Logger{},
		Mac: &mac.Options{
			About: &mac.AboutInfo{
				Title:   "Paisa",
				Message: fmt.Sprintf("Version %s \nCopyright © 2022 - 2026 \nAnantha Kumaran", version.Version),
				Icon:    icon,
			},
		},

		Linux: &linux.Options{
			Icon:             icon,
			ProgramName:      "Paisa",
			WebviewGpuPolicy: linuxGpuPolicy,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
