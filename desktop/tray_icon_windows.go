//go:build windows

package main

import (
	_ "embed"

	"github.com/getlantern/systray"
)

//go:embed build/windows/icon.ico
var trayIcon []byte

func setTrayIcon() {
	systray.SetIcon(trayIcon)
}
