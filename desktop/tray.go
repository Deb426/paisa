//go:build linux || windows

package main

import (
	"sync"

	"github.com/getlantern/systray"
	log "github.com/sirupsen/logrus"
)

var trayStartOnLogin = struct {
	sync.RWMutex
	item *systray.MenuItem
}{}

func registerTray(app *App) {
	systray.Register(func() {
		setTrayIcon()
		systray.SetTitle("Paisa")
		systray.SetTooltip("Paisa personal finance manager")

		open := systray.AddMenuItem("Open Paisa", "Show the Paisa window")
		settings := app.GetTraySettings()
		startOnLogin := systray.AddMenuItemCheckbox("Start at login (minimized)", "Start Paisa in the tray when you sign in", settings.StartOnLogin)
		quit := systray.AddMenuItem("Quit completely", "Close Paisa and stop the tray")

		trayStartOnLogin.Lock()
		trayStartOnLogin.item = startOnLogin
		trayStartOnLogin.Unlock()

		go func() {
			for {
				select {
				case <-app.trayStop:
					return
				case <-open.ClickedCh:
					app.showWindow()
				case <-startOnLogin.ClickedCh:
					current := app.GetTraySettings().StartOnLogin
					if err := app.SetStartOnLogin(!current); err != nil {
						refreshTrayAutostart(current)
						log.Errorf("Could not update login startup: %s", err)
					}
				case <-quit.ClickedCh:
					app.QuitCompletely()
				}
			}
		}()
	}, nil)
}

func refreshTrayAutostart(enabled bool) {
	trayStartOnLogin.RLock()
	item := trayStartOnLogin.item
	trayStartOnLogin.RUnlock()
	if item == nil {
		return
	}
	if enabled {
		item.Check()
	} else {
		item.Uncheck()
	}
}

func stopTray() {
	systray.Quit()
}
