package tray

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

const minimizedArgument = "--minimized"
const DefaultWebPort = 7500

// Settings are the desktop preferences exposed to the desktop UI.
type Settings struct {
	CloseToTray  bool `json:"closeToTray"`
	StartOnLogin bool `json:"startOnLogin"`
	WebPort      int  `json:"webPort"`
}

// Supported reports whether this build has a system tray implementation.
func Supported() bool {
	return runtime.GOOS == "linux" || runtime.GOOS == "windows"
}

func settingsPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find the Paisa settings folder: %w", err)
	}
	return filepath.Join(configDir, "paisa", "tray.json"), nil
}

// LoadSettings reads persisted desktop preferences and the operating system's
// autostart setting. Closing to the tray is enabled by default and web hosting
// uses port 7500 by default.
func LoadSettings() (Settings, error) {
	settings, err := loadPreferences()
	if err != nil {
		return settings, err
	}
	settings.StartOnLogin, err = IsStartOnLoginEnabled()
	if err != nil {
		return settings, err
	}
	return settings, nil
}

type storedSettings struct {
	CloseToTray *bool `json:"closeToTray"`
	WebPort     *int  `json:"webPort"`
}

func loadPreferences() (Settings, error) {
	settings := Settings{CloseToTray: true, WebPort: DefaultWebPort}
	path, err := settingsPath()
	if err != nil {
		return settings, err
	}
	content, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return settings, fmt.Errorf("read tray settings %q: %w", path, err)
	}
	if err == nil {
		var stored storedSettings
		if err := json.Unmarshal(content, &stored); err != nil {
			return settings, fmt.Errorf("parse tray settings %q: %w", path, err)
		}
		if stored.CloseToTray != nil {
			settings.CloseToTray = *stored.CloseToTray
		}
		if stored.WebPort != nil && validWebPort(*stored.WebPort) {
			settings.WebPort = *stored.WebPort
		}
	}
	return settings, nil
}

// SaveCloseToTray persists the window-close behavior.
func SaveCloseToTray(enabled bool) error {
	settings, err := loadPreferences()
	if err != nil {
		return err
	}
	settings.CloseToTray = enabled
	return savePreferences(settings)
}

// SaveWebPort persists the desktop app's local web server port.
func SaveWebPort(port int) error {
	if !validWebPort(port) {
		return fmt.Errorf("web server port must be between 1 and 65535")
	}
	settings, err := loadPreferences()
	if err != nil {
		return err
	}
	settings.WebPort = port
	return savePreferences(settings)
}

func validWebPort(port int) bool {
	return port >= 1 && port <= 65535
}

func savePreferences(settings Settings) error {
	path, err := settingsPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		return fmt.Errorf("create tray settings folder: %w", err)
	}
	content, err := json.MarshalIndent(struct {
		CloseToTray bool `json:"closeToTray"`
		WebPort     int  `json:"webPort"`
	}{CloseToTray: settings.CloseToTray, WebPort: settings.WebPort}, "", "  ")
	if err != nil {
		return fmt.Errorf("encode tray settings: %w", err)
	}

	temporary, err := os.CreateTemp(filepath.Dir(path), ".tray-settings-*")
	if err != nil {
		return fmt.Errorf("create tray settings file: %w", err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if err := temporary.Chmod(0600); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("protect tray settings file: %w", err)
	}
	if _, err := temporary.Write(content); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("write tray settings: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("sync tray settings: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close tray settings file: %w", err)
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return fmt.Errorf("save tray settings: %w", err)
	}
	return nil
}
