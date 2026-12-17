//go:build !linux && !windows

package main

func registerTray(*App)         {}
func refreshTrayAutostart(bool) {}
func stopTray()                 {}
func setTrayIcon()              {}
