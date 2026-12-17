//go:build linux

package tray

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func autostartPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find the autostart folder: %w", err)
	}
	return filepath.Join(configDir, "autostart", "paisa.desktop"), nil
}

func IsStartOnLoginEnabled() (bool, error) {
	path, err := autostartPath()
	if err != nil {
		return false, err
	}
	_, err = os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("inspect the Paisa autostart entry: %w", err)
	}
	return true, nil
}

func SetStartOnLoginEnabled(enabled bool) error {
	path, err := autostartPath()
	if err != nil {
		return err
	}
	if !enabled {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove the Paisa autostart entry: %w", err)
		}
		return nil
	}

	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find the Paisa executable: %w", err)
	}
	if executable, err = filepath.Abs(executable); err != nil {
		return fmt.Errorf("resolve the Paisa executable path: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		return fmt.Errorf("create the autostart folder: %w", err)
	}
	entry := strings.Join([]string{
		"[Desktop Entry]",
		"Type=Application",
		"Name=Paisa",
		"Comment=Personal finance manager",
		"Exec=" + desktopExecArgument(executable) + " " + minimizedArgument,
		"Icon=paisa",
		"Terminal=false",
		"X-GNOME-Autostart-enabled=true",
		"",
	}, "\n")
	temporary, err := os.CreateTemp(filepath.Dir(path), ".paisa-autostart-*")
	if err != nil {
		return fmt.Errorf("create the Paisa autostart entry: %w", err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if err := temporary.Chmod(0644); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("set autostart entry permissions: %w", err)
	}
	if _, err := temporary.WriteString(entry); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("write the Paisa autostart entry: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("sync the Paisa autostart entry: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close the Paisa autostart entry: %w", err)
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return fmt.Errorf("save the Paisa autostart entry: %w", err)
	}
	return nil
}

func desktopExecArgument(value string) string {
	value = strings.ReplaceAll(value, "%", "%%")
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `"`, `\"`)
	return `"` + value + `"`
}
