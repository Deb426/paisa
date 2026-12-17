//go:build !linux && !windows

package tray

import "errors"

func IsStartOnLoginEnabled() (bool, error) {
	return false, nil
}

func SetStartOnLoginEnabled(bool) error {
	return errors.New("starting Paisa at login is supported on Ubuntu and Windows")
}
