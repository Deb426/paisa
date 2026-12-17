//go:build windows

package tray

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const (
	currentUserRunKey = `Software\Microsoft\Windows\CurrentVersion\Run`
	autostartValue    = "Paisa"
)

func IsStartOnLoginEnabled() (bool, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, currentUserRunKey, registry.QUERY_VALUE)
	if err == registry.ErrNotExist {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("open the Windows startup settings: %w", err)
	}
	defer key.Close()
	_, _, err = key.GetStringValue(autostartValue)
	if err == registry.ErrNotExist {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read the Paisa startup setting: %w", err)
	}
	return true, nil
}

func SetStartOnLoginEnabled(enabled bool) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, currentUserRunKey, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("open the Windows startup settings: %w", err)
	}
	defer key.Close()
	if !enabled {
		if err := key.DeleteValue(autostartValue); err != nil && err != registry.ErrNotExist {
			return fmt.Errorf("remove the Paisa startup setting: %w", err)
		}
		return nil
	}
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find the Paisa executable: %w", err)
	}
	command := `"` + strings.ReplaceAll(executable, `"`, `\"`) + `" ` + minimizedArgument
	if err := key.SetStringValue(autostartValue, command); err != nil {
		return fmt.Errorf("enable Paisa at Windows login: %w", err)
	}
	return nil
}
