package server

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ananthakumaran/paisa/internal/cache"
	"github.com/ananthakumaran/paisa/internal/config"
	"github.com/ananthakumaran/paisa/internal/model"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

const (
	idleStatusEndpoint       = "/api/idle"
	idleSyncAfter            = 5 * time.Minute
	idleSyncCheckInterval    = 30 * time.Second
	idleSyncJournalStableFor = 30 * time.Second
	idleSyncClientLease      = 3 * time.Minute
	idleSyncRetryDelay       = 5 * time.Minute
	maxIdleClientIDLength    = 128
)

type idleClientActivity struct {
	ClientID     string `json:"clientId"`
	JournalDirty bool   `json:"journalDirty"`
	Active       bool   `json:"active"`
}

type idleClientState struct {
	lastSeen     time.Time
	journalDirty bool
	active       bool
}

// IdleSyncCoordinator serializes background journal syncs with web requests,
// and tracks browser clients that are active or have unsaved journal changes.
type IdleSyncCoordinator struct {
	db *gorm.DB

	requestGate    sync.RWMutex
	mu             sync.Mutex
	lastActivity   time.Time
	activeRequests int
	clients        map[string]idleClientState

	lastSyncedFingerprint string
	candidateFingerprint  string
	candidateSince        time.Time
	retryAfter            time.Time

	lifecycleMu sync.Mutex
	started     bool
	stop        chan struct{}
	done        chan struct{}
}

func newIdleSyncCoordinator(db *gorm.DB) *IdleSyncCoordinator {
	return &IdleSyncCoordinator{
		db:           db,
		lastActivity: time.Now(),
		clients:      make(map[string]idleClientState),
	}
}

func (coordinator *IdleSyncCoordinator) requestActivityMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if path == idleStatusEndpoint || path == "/host/status" {
			c.Next()
			return
		}

		coordinator.requestGate.RLock()
		coordinator.mu.Lock()
		coordinator.activeRequests++
		coordinator.lastActivity = time.Now()
		coordinator.mu.Unlock()

		defer func() {
			coordinator.mu.Lock()
			coordinator.activeRequests--
			coordinator.lastActivity = time.Now()
			coordinator.mu.Unlock()
			coordinator.requestGate.RUnlock()
		}()
		c.Next()
	}
}

func (coordinator *IdleSyncCoordinator) reportClientActivity(c *gin.Context) {
	var activity idleClientActivity
	if err := c.ShouldBindJSON(&activity); err != nil {
		c.JSON(400, gin.H{"success": false, "error": err.Error()})
		return
	}
	if activity.ClientID == "" || len(activity.ClientID) > maxIdleClientIDLength {
		c.JSON(400, gin.H{"success": false, "error": "invalid client id"})
		return
	}

	now := time.Now()
	coordinator.mu.Lock()
	for clientID, status := range coordinator.clients {
		if now.Sub(status.lastSeen) > idleSyncClientLease {
			delete(coordinator.clients, clientID)
		}
	}
	coordinator.clients[activity.ClientID] = idleClientState{
		lastSeen:     now,
		journalDirty: activity.JournalDirty,
		active:       activity.Active,
	}
	if activity.Active {
		coordinator.lastActivity = now
	}
	coordinator.mu.Unlock()
	c.JSON(200, gin.H{"success": true})
}

// Start begins checking for an idle period. The first journal sync is deferred
// until the app has been idle for idleSyncAfter.
func (coordinator *IdleSyncCoordinator) Start() {
	coordinator.lifecycleMu.Lock()
	if coordinator.started {
		coordinator.lifecycleMu.Unlock()
		return
	}
	coordinator.started = true
	coordinator.stop = make(chan struct{})
	coordinator.done = make(chan struct{})
	coordinator.mu.Lock()
	coordinator.lastActivity = time.Now()
	coordinator.mu.Unlock()
	stop := coordinator.stop
	done := coordinator.done
	coordinator.lifecycleMu.Unlock()

	go func() {
		defer close(done)
		ticker := time.NewTicker(idleSyncCheckInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				coordinator.syncIfIdle()
			case <-stop:
				return
			}
		}
	}()
}

// Stop stops idle checks and waits for an in-progress sync to finish.
func (coordinator *IdleSyncCoordinator) Stop() {
	coordinator.lifecycleMu.Lock()
	if !coordinator.started {
		coordinator.lifecycleMu.Unlock()
		return
	}
	stop := coordinator.stop
	done := coordinator.done
	coordinator.started = false
	close(stop)
	coordinator.lifecycleMu.Unlock()
	<-done
}

// AcquireDatabaseMaintenance prevents an automatic sync or HTTP database
// request from racing a desktop database migration.
func (coordinator *IdleSyncCoordinator) AcquireDatabaseMaintenance() func() {
	coordinator.requestGate.Lock()
	return coordinator.requestGate.Unlock
}

func (coordinator *IdleSyncCoordinator) syncIfIdle() {
	if !coordinator.requestGate.TryLock() {
		return
	}
	defer coordinator.requestGate.Unlock()
	if coordinator.db == nil || coordinator.db.Dialector == nil || config.GetConfig().Readonly {
		return
	}

	now := time.Now()
	if !coordinator.isIdle(now) {
		return
	}

	fingerprint, err := journalFingerprint()
	if err != nil {
		log.Warnf("Could not inspect the journal before idle sync: %s", err)
		return
	}
	if fingerprint == "" {
		return
	}

	coordinator.mu.Lock()
	if fingerprint == coordinator.lastSyncedFingerprint {
		coordinator.candidateFingerprint = ""
		coordinator.candidateSince = time.Time{}
		coordinator.mu.Unlock()
		return
	}
	if fingerprint != coordinator.candidateFingerprint {
		coordinator.candidateFingerprint = fingerprint
		coordinator.candidateSince = now
		coordinator.mu.Unlock()
		return
	}
	if now.Sub(coordinator.candidateSince) < idleSyncJournalStableFor || now.Before(coordinator.retryAfter) {
		coordinator.mu.Unlock()
		return
	}
	coordinator.mu.Unlock()

	log.Info("Syncing journal after Paisa became idle")
	cache.Clear()
	message, err := model.SyncJournal(coordinator.db)
	cache.Clear()
	if err != nil {
		log.Warnf("Could not sync journal while idle: %s", message)
		coordinator.mu.Lock()
		coordinator.retryAfter = time.Now().Add(idleSyncRetryDelay)
		coordinator.mu.Unlock()
		return
	}

	coordinator.mu.Lock()
	coordinator.lastSyncedFingerprint = fingerprint
	coordinator.candidateFingerprint = ""
	coordinator.candidateSince = time.Time{}
	coordinator.retryAfter = time.Time{}
	coordinator.mu.Unlock()
	log.Info("Idle journal sync completed")
}

func (coordinator *IdleSyncCoordinator) isIdle(now time.Time) bool {
	coordinator.mu.Lock()
	defer coordinator.mu.Unlock()
	if coordinator.activeRequests > 0 || now.Sub(coordinator.lastActivity) < idleSyncAfter {
		return false
	}

	for clientID, status := range coordinator.clients {
		if now.Sub(status.lastSeen) > idleSyncClientLease {
			delete(coordinator.clients, clientID)
			continue
		}
		if status.journalDirty || status.active {
			return false
		}
	}
	return true
}

func journalFingerprint() (string, error) {
	journalPath := config.GetJournalPath()
	root := filepath.Dir(journalPath)
	extension := filepath.Ext(journalPath)

	entries := make([]string, 0)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || (path != journalPath && (extension == "" || filepath.Ext(path) != extension)) {
			return nil
		}
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		entries = append(entries, fmt.Sprintf("%s\x00%d\x00%d", relative, info.Size(), info.ModTime().UnixNano()))
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if len(entries) == 0 {
		return "", nil
	}

	sort.Strings(entries)
	digest := sha256.Sum256([]byte(strings.Join(entries, "\n")))
	return hex.EncodeToString(digest[:]), nil
}
