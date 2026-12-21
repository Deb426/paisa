package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ananthakumaran/paisa/internal/config"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"gopkg.in/yaml.v3"
	"gorm.io/gorm"

	"github.com/ananthakumaran/paisa/cmd"
	"github.com/ananthakumaran/paisa/internal/model"
	"github.com/ananthakumaran/paisa/internal/server"
	"github.com/ananthakumaran/paisa/internal/tray"
	"github.com/ananthakumaran/paisa/internal/utils"
	log "github.com/sirupsen/logrus"
)

// App struct
type App struct {
	ctx             context.Context
	db              gorm.DB
	traySettingsMu  sync.RWMutex
	traySettings    tray.Settings
	quitting        bool
	trayStop        chan struct{}
	trayStopOnce    sync.Once
	webPortChangeMu sync.Mutex
	webServerMu     sync.RWMutex
	webHandler      http.Handler
	webServer       *http.Server
	webServerPort   int
	webServerError  string
	idleSync        *server.IdleSyncCoordinator
}

type DesktopSettings struct {
	CloseToTray      bool   `json:"closeToTray"`
	StartOnLogin     bool   `json:"startOnLogin"`
	WebPort          int    `json:"webPort"`
	WebURL           string `json:"webURL"`
	WebServerRunning bool   `json:"webServerRunning"`
	WebServerError   string `json:"webServerError,omitempty"`
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		traySettings: tray.Settings{CloseToTray: true, WebPort: tray.DefaultWebPort},
		trayStop:     make(chan struct{}),
	}
}

func (a *App) setWebHandler(handler http.Handler) {
	a.webServerMu.Lock()
	a.webHandler = handler
	a.webServerMu.Unlock()
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.traySettingsMu.Lock()
	a.ctx = ctx
	a.traySettingsMu.Unlock()
	if settings, err := tray.LoadSettings(); err != nil {
		log.Warnf("Could not load tray settings: %s", err)
	} else {
		a.traySettingsMu.Lock()
		a.traySettings = settings
		a.traySettingsMu.Unlock()
	}
	refreshTrayAutostart(a.GetTraySettings().StartOnLogin)

	dataDirectory, err := config.LoadDataDirectoryPreference()
	if err != nil {
		log.Fatal("Failed to read the Paisa data directory setting: ", err)
	}
	if dataDirectory != "" {
		if err := os.Setenv("PAISA_DATA_DIR", dataDirectory); err != nil {
			log.Fatal("Failed to set the Paisa data directory: ", err)
		}
	} else if err := os.Unsetenv("PAISA_DATA_DIR"); err != nil {
		log.Fatal("Failed to clear the Paisa data directory setting: ", err)
	}
	cmd.InitConfig()
	if !isMinimizedLaunch() {
		runtime.WindowMaximise(ctx)
	}

	db, err := utils.OpenDB()
	if err != nil {
		log.Fatal(err)
	}

	model.AutoMigrate(db)

	a.db = *db
	if a.idleSync != nil {
		a.idleSync.Start()
	}
	settings := a.GetTraySettings()
	if err := a.startLocalWebServer(settings.WebPort); err != nil {
		log.Errorf("Could not serve Paisa on 0.0.0.0:%d: %s", settings.WebPort, err)
	}
}

func (a *App) GetTraySettings() DesktopSettings {
	a.traySettingsMu.RLock()
	settings := a.traySettings
	a.traySettingsMu.RUnlock()

	a.webServerMu.RLock()
	defer a.webServerMu.RUnlock()
	webPort := settings.WebPort
	if a.webServer != nil {
		webPort = a.webServerPort
	}
	return DesktopSettings{
		CloseToTray:      settings.CloseToTray,
		StartOnLogin:     settings.StartOnLogin,
		WebPort:          settings.WebPort,
		WebURL:           localWebURL(webPort),
		WebServerRunning: a.webServer != nil,
		WebServerError:   a.webServerError,
	}
}

func (a *App) SupportsTray() bool {
	return tray.Supported()
}

func (a *App) SetCloseToTray(enabled bool) error {
	if !tray.Supported() {
		return fmt.Errorf("tray controls are supported on Ubuntu and Windows")
	}
	if err := tray.SaveCloseToTray(enabled); err != nil {
		return err
	}
	a.traySettingsMu.Lock()
	a.traySettings.CloseToTray = enabled
	a.traySettingsMu.Unlock()
	a.emitTraySettings(a.GetTraySettings())
	return nil
}

func (a *App) SetStartOnLogin(enabled bool) error {
	if !tray.Supported() {
		return fmt.Errorf("starting Paisa at login is supported on Ubuntu and Windows")
	}
	if err := tray.SetStartOnLoginEnabled(enabled); err != nil {
		return err
	}
	a.traySettingsMu.Lock()
	a.traySettings.StartOnLogin = enabled
	a.traySettingsMu.Unlock()
	refreshTrayAutostart(enabled)
	a.emitTraySettings(a.GetTraySettings())
	return nil
}

func (a *App) SetWebPort(port int) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("web server port must be between 1 and 65535")
	}

	a.webPortChangeMu.Lock()
	defer a.webPortChangeMu.Unlock()

	a.webServerMu.RLock()
	alreadyServing := a.webServer != nil && a.webServerPort == port
	a.webServerMu.RUnlock()
	if alreadyServing {
		return nil
	}

	webServer, listener, err := a.prepareLocalWebServer(port)
	if err != nil {
		a.recordWebServerError(err)
		a.emitTraySettings(a.GetTraySettings())
		return err
	}
	if err := tray.SaveWebPort(port); err != nil {
		_ = listener.Close()
		return err
	}

	a.installLocalWebServer(webServer, listener, port)
	a.traySettingsMu.Lock()
	a.traySettings.WebPort = port
	a.traySettingsMu.Unlock()
	a.emitTraySettings(a.GetTraySettings())
	return nil
}

func (a *App) startLocalWebServer(port int) error {
	a.webPortChangeMu.Lock()
	defer a.webPortChangeMu.Unlock()

	webServer, listener, err := a.prepareLocalWebServer(port)
	if err != nil {
		a.recordWebServerError(err)
		return err
	}
	a.installLocalWebServer(webServer, listener, port)
	return nil
}

func (a *App) prepareLocalWebServer(port int) (*http.Server, net.Listener, error) {
	a.webServerMu.RLock()
	handler := a.webHandler
	a.webServerMu.RUnlock()
	if handler == nil {
		return nil, nil, fmt.Errorf("web server is not initialized")
	}

	address := net.JoinHostPort("0.0.0.0", strconv.Itoa(port))
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return nil, nil, fmt.Errorf("listen on %s: %w", address, err)
	}
	return &http.Server{
		Addr:              address,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}, listener, nil
}

func (a *App) installLocalWebServer(webServer *http.Server, listener net.Listener, port int) {
	a.webServerMu.Lock()
	previous := a.webServer
	a.webServer = webServer
	a.webServerPort = port
	a.webServerError = ""
	a.webServerMu.Unlock()

	log.Infof("Serving Paisa web UI on 0.0.0.0:%d", port)
	go func() {
		if err := webServer.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			a.webServerMu.Lock()
			active := a.webServer == webServer
			if active {
				a.webServer = nil
				a.webServerPort = 0
				a.webServerError = err.Error()
			}
			a.webServerMu.Unlock()
			log.Errorf("Paisa web server stopped: %s", err)
			if active {
				a.emitTraySettings(a.GetTraySettings())
			}
		}
	}()

	if previous != nil {
		go shutdownLocalWebServer(previous)
	}
}

func (a *App) recordWebServerError(err error) {
	a.webServerMu.Lock()
	if a.webServer == nil {
		a.webServerError = err.Error()
	}
	a.webServerMu.Unlock()
}

func localWebURL(port int) string {
	return "http://127.0.0.1:" + strconv.Itoa(port)
}

func shutdownLocalWebServer(webServer *http.Server) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := webServer.Shutdown(ctx); err != nil {
		log.Warnf("Could not gracefully stop Paisa web server: %s", err)
		_ = webServer.Close()
	}
}

func (a *App) stopLocalWebServer() {
	a.webPortChangeMu.Lock()
	defer a.webPortChangeMu.Unlock()

	a.webServerMu.Lock()
	webServer := a.webServer
	a.webServer = nil
	a.webServerPort = 0
	a.webServerMu.Unlock()
	if webServer != nil {
		shutdownLocalWebServer(webServer)
	}
}

func (a *App) QuitCompletely() {
	a.traySettingsMu.Lock()
	a.quitting = true
	ctx := a.ctx
	a.traySettingsMu.Unlock()
	if ctx != nil {
		runtime.Quit(ctx)
	}
}

func (a *App) showWindow() {
	a.traySettingsMu.RLock()
	ctx := a.ctx
	a.traySettingsMu.RUnlock()
	if ctx == nil {
		return
	}
	runtime.WindowShow(ctx)
	runtime.WindowUnminimise(ctx)
	runtime.WindowMaximise(ctx)
}

func (a *App) beforeClose(ctx context.Context) bool {
	a.traySettingsMu.RLock()
	closeToTray := a.traySettings.CloseToTray
	quitting := a.quitting
	a.traySettingsMu.RUnlock()
	if !tray.Supported() || !closeToTray || quitting {
		return false
	}
	runtime.WindowHide(ctx)
	return true
}

func (a *App) secondInstanceLaunched(args []string) {
	if !containsMinimizedArgument(args) {
		a.showWindow()
	}
}

func (a *App) shutdown(context.Context) {
	if a.idleSync != nil {
		a.idleSync.Stop()
	}
	a.stopLocalWebServer()
	a.trayStopOnce.Do(func() { close(a.trayStop) })
	stopTray()
}

func (a *App) emitTraySettings(settings DesktopSettings) {
	a.traySettingsMu.RLock()
	ctx := a.ctx
	a.traySettingsMu.RUnlock()
	if ctx != nil {
		runtime.EventsEmit(ctx, "paisa:tray-settings", settings)
	}
}

func isMinimizedLaunch() bool {
	return containsMinimizedArgument(os.Args[1:])
}

func containsMinimizedArgument(args []string) bool {
	for _, arg := range args {
		if arg == "--minimized" {
			return true
		}
	}
	return false
}

func (a *App) GetDataDirectory() string {
	return config.GetConfigDir()
}

func (a *App) ChooseDataDirectory() (string, error) {
	directory, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:                "Choose Paisa data directory",
		DefaultDirectory:     config.GetConfigDir(),
		CanCreateDirectories: true,
	})
	if err != nil {
		return "", fmt.Errorf("choose data directory: %w", err)
	}
	if directory == "" {
		return "", nil
	}
	if err := a.changeDataDirectory(directory); err != nil {
		return "", err
	}
	return config.GetConfigDir(), nil
}

func (a *App) changeDataDirectory(directory string) error {
	directory, err := filepath.Abs(directory)
	if err != nil {
		return fmt.Errorf("resolve selected data directory: %w", err)
	}
	info, err := os.Stat(directory)
	if err != nil {
		return fmt.Errorf("selected data directory %q is unavailable: %w", directory, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("selected data directory %q is not a folder", directory)
	}

	probe, err := os.CreateTemp(directory, ".paisa-write-check-*")
	if err != nil {
		return fmt.Errorf("selected data directory %q is not writable: %w", directory, err)
	}
	probePath := probe.Name()
	if err := probe.Close(); err != nil {
		_ = os.Remove(probePath)
		return fmt.Errorf("check selected data directory %q: %w", directory, err)
	}
	if err := os.Remove(probePath); err != nil {
		return fmt.Errorf("check selected data directory %q: %w", directory, err)
	}

	currentDirectory := config.GetConfigDir()
	currentInfo, err := os.Stat(currentDirectory)
	if err != nil {
		return fmt.Errorf("current data directory %q is unavailable: %w", currentDirectory, err)
	}
	if os.SameFile(currentInfo, info) {
		if err := config.SaveDataDirectoryPreference(directory); err != nil {
			return err
		}
		return nil
	}

	targetConfigPath := filepath.Join(directory, "paisa.yaml")
	var nextConfig config.Config
	var migration *dataMigration
	targetConfigInfo, err := os.Stat(targetConfigPath)
	switch {
	case err == nil:
		if !targetConfigInfo.Mode().IsRegular() {
			return fmt.Errorf("%q is not a regular config file", targetConfigPath)
		}
		content, err := os.ReadFile(targetConfigPath)
		if err != nil {
			return fmt.Errorf("read config in selected data directory: %w", err)
		}
		nextConfig, err = config.ParseConfig(content)
		if err != nil {
			return fmt.Errorf("selected data directory has an invalid paisa.yaml: %w", err)
		}
		if err := validateDataDirectoryConfig(directory, nextConfig); err != nil {
			return err
		}
	case os.IsNotExist(err):
		nextConfig = config.GetConfig()
		journalPath := config.GetJournalPath()
		databasePath := config.GetDBPath()
		journalName := filepath.Base(journalPath)
		databaseName := filepath.Base(databasePath)
		if journalName == "" || databaseName == "" || journalName == "paisa.yaml" || databaseName == "paisa.yaml" || journalName == databaseName {
			return fmt.Errorf("the current journal and database filenames cannot be moved into a data directory")
		}
		nextConfig.JournalPath = journalName
		nextConfig.DBPath = databaseName
		if nextConfig.SheetsDirectory != "" && !filepath.IsAbs(nextConfig.SheetsDirectory) {
			nextConfig.SheetsDirectory = filepath.Join(currentDirectory, nextConfig.SheetsDirectory)
		}
		configContent, err := yaml.Marshal(nextConfig)
		if err != nil {
			return fmt.Errorf("prepare config for selected data directory: %w", err)
		}
		configInfo, err := os.Stat(config.GetConfigPath())
		if err != nil {
			return fmt.Errorf("read current config file metadata: %w", err)
		}
		migration = &dataMigration{
			configContent: configContent,
			configMode:    configInfo.Mode().Perm(),
			journalPath:   journalPath,
			databasePath:  databasePath,
			journalName:   journalName,
			databaseName:  databaseName,
		}
	case err != nil:
		return fmt.Errorf("inspect selected data directory: %w", err)
	}

	var releaseDatabaseMaintenance func()
	if a.idleSync != nil {
		releaseDatabaseMaintenance = a.idleSync.AcquireDatabaseMaintenance()
		defer releaseDatabaseMaintenance()
	}
	if err := closeDatabase(&a.db); err != nil {
		return fmt.Errorf("close current database: %w", err)
	}

	oldConfigPath := config.GetConfigPath()
	restore := func(cause error) error {
		if err := config.LoadConfigAt(oldConfigPath); err != nil {
			return fmt.Errorf("%w; could not restore the previous config: %v", cause, err)
		}
		database, err := utils.OpenDB()
		if err != nil {
			return fmt.Errorf("%w; could not reopen the previous database: %v", cause, err)
		}
		model.AutoMigrate(database)
		a.db = *database
		return cause
	}

	if migration != nil {
		if err := migrateDataFiles(directory, *migration); err != nil {
			return restore(err)
		}
	}
	if err := config.LoadConfigAt(targetConfigPath); err != nil {
		return restore(fmt.Errorf("load config from selected data directory: %w", err))
	}
	database, err := utils.OpenDB()
	if err != nil {
		return restore(fmt.Errorf("open database in selected data directory: %w", err))
	}
	model.AutoMigrate(database)
	if err := config.SaveDataDirectoryPreference(directory); err != nil {
		_ = closeDatabase(database)
		return restore(err)
	}
	a.db = *database
	return nil
}

type dataMigration struct {
	configContent []byte
	configMode    os.FileMode
	journalPath   string
	databasePath  string
	journalName   string
	databaseName  string
}

func validateDataDirectoryConfig(directory string, current config.Config) error {
	journalPath := resolveDataPath(directory, current.JournalPath)
	databasePath := resolveDataPath(directory, current.DBPath)
	if !isWithinDirectory(directory, journalPath) || !isWithinDirectory(directory, databasePath) {
		return fmt.Errorf("the selected folder's paisa.yaml must keep the journal and database inside %q", directory)
	}
	journalInfo, err := os.Stat(journalPath)
	if err != nil {
		return fmt.Errorf("journal in selected data directory is unavailable: %w", err)
	}
	if !journalInfo.Mode().IsRegular() {
		return fmt.Errorf("journal in selected data directory %q is not a regular file", journalPath)
	}
	if err := os.MkdirAll(filepath.Dir(databasePath), 0750); err != nil {
		return fmt.Errorf("prepare database folder in selected data directory: %w", err)
	}
	return nil
}

func resolveDataPath(directory, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Clean(filepath.Join(directory, path))
}

func isWithinDirectory(directory, path string) bool {
	relative, err := filepath.Rel(directory, path)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) && !filepath.IsAbs(relative)
}

func closeDatabase(database *gorm.DB) error {
	sqlDatabase, err := database.DB()
	if err != nil {
		return err
	}
	return sqlDatabase.Close()
}

func migrateDataFiles(directory string, migration dataMigration) error {
	journalInfo, err := os.Stat(migration.journalPath)
	if err != nil {
		return fmt.Errorf("current journal %q is unavailable: %w", migration.journalPath, err)
	}
	databaseInfo, err := os.Stat(migration.databasePath)
	if err != nil {
		return fmt.Errorf("current database %q is unavailable: %w", migration.databasePath, err)
	}

	for _, name := range []string{"paisa.yaml", migration.journalName, migration.databaseName, migration.databaseName + "-wal"} {
		if _, err := os.Lstat(filepath.Join(directory, name)); err == nil {
			return fmt.Errorf("selected data directory already contains %q; choose an empty folder or one with its own paisa.yaml", name)
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("inspect %q in selected data directory: %w", name, err)
		}
	}

	files := []struct {
		name   string
		mode   os.FileMode
		data   []byte
		source string
	}{
		{name: migration.journalName, mode: journalInfo.Mode().Perm(), source: migration.journalPath},
		{name: migration.databaseName, mode: databaseInfo.Mode().Perm(), source: migration.databasePath},
		{name: "paisa.yaml", mode: migration.configMode, data: migration.configContent},
	}
	walPath := migration.databasePath + "-wal"
	if walInfo, err := os.Stat(walPath); err == nil {
		files = append(files, struct {
			name   string
			mode   os.FileMode
			data   []byte
			source string
		}{name: migration.databaseName + "-wal", mode: walInfo.Mode().Perm(), source: walPath})
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("inspect current database journal: %w", err)
	}

	created := make([]string, 0, len(files))
	cleanup := func() {
		for _, path := range created {
			_ = os.Remove(path)
		}
	}
	for _, file := range files {
		destination := filepath.Join(directory, file.name)
		output, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, file.mode)
		if err != nil {
			cleanup()
			return fmt.Errorf("create %q in selected data directory: %w", file.name, err)
		}
		created = append(created, destination)
		if len(file.data) > 0 {
			_, err = output.Write(file.data)
		} else {
			var input *os.File
			input, err = os.Open(file.source)
			if err == nil {
				_, err = io.Copy(output, input)
				closeErr := input.Close()
				if err == nil {
					err = closeErr
				}
			}
		}
		if err == nil {
			err = output.Sync()
		}
		closeErr := output.Close()
		if err == nil {
			err = closeErr
		}
		if err != nil {
			cleanup()
			return fmt.Errorf("copy %q into selected data directory: %w", file.name, err)
		}
	}
	return nil
}
