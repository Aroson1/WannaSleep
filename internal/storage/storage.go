package storage

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

// AppData represents persistent application data
type AppData struct {
	UniqueID       string          `json:"unique_id"`
	ConfigPath     string          `json:"config_path"`
	SchedulerState string          `json:"scheduler_state"` // "running", "stopped", "paused"
	ZoomAPI        ZoomAPISettings `json:"zoom_api"`
	LastStarted    string          `json:"last_started"`
	TotalRuns      int             `json:"total_runs"`
	VerboseMode    bool            `json:"verbose_mode"`
}

// ZoomAPISettings stores Zoom API credentials
type ZoomAPISettings struct {
	Enabled      bool   `json:"enabled"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	AccountID    string `json:"account_id"`
}

// Storage handles persistent data storage
type Storage struct {
	mu       sync.RWMutex
	data     AppData
	dataPath string
}

var (
	instance *Storage
	once     sync.Once
)

// GetStorage returns the singleton storage instance
func GetStorage() *Storage {
	once.Do(func() {
		instance = &Storage{}
		instance.initialize()
	})
	return instance
}

// getAppDataDir returns the appropriate app data directory for the OS
func getAppDataDir() string {
	var baseDir string

	switch runtime.GOOS {
	case "windows":
		baseDir = os.Getenv("APPDATA")
		if baseDir == "" {
			baseDir = os.Getenv("LOCALAPPDATA")
		}
		if baseDir == "" {
			baseDir = filepath.Join(os.Getenv("USERPROFILE"), "AppData", "Roaming")
		}
	case "darwin":
		homeDir, _ := os.UserHomeDir()
		baseDir = filepath.Join(homeDir, "Library", "Application Support")
	default: // Linux and others
		// Try XDG_DATA_HOME first, then fall back to ~/.local/share
		baseDir = os.Getenv("XDG_DATA_HOME")
		if baseDir == "" {
			homeDir, _ := os.UserHomeDir()
			baseDir = filepath.Join(homeDir, ".local", "share")
		}
	}

	appDir := filepath.Join(baseDir, "wannasleep")
	
	// Create directory if it doesn't exist
	if err := os.MkdirAll(appDir, 0755); err != nil {
		// Fall back to current directory silently
		return "."
	}

	return appDir
}

// generateUniqueID creates a unique identifier for this machine
func generateUniqueID() string {
	// Generate 8 random bytes (16 hex chars)
	bytes := make([]byte, 8)
	if _, err := rand.Read(bytes); err != nil {
		// Fallback to timestamp-based ID
		return fmt.Sprintf("ws-%d", os.Getpid())
	}
	return fmt.Sprintf("ws-%s", hex.EncodeToString(bytes))
}

// initialize loads or creates the app data
func (s *Storage) initialize() {
	s.dataPath = filepath.Join(getAppDataDir(), "appdata.json")

	// Try to load existing data
	if data, err := os.ReadFile(s.dataPath); err == nil {
		if err := json.Unmarshal(data, &s.data); err != nil {
			// Could not parse, create default
			s.createDefault()
		}
	} else {
		s.createDefault()
	}

	// Increment run count and save
	s.data.TotalRuns++
	s.Save()
}

// createDefault creates default app data with a new unique ID
func (s *Storage) createDefault() {
	s.data = AppData{
		UniqueID:       generateUniqueID(),
		ConfigPath:     "class_config.json",
		SchedulerState: "stopped",
		ZoomAPI: ZoomAPISettings{
			Enabled: false,
		},
		TotalRuns:   0,
		VerboseMode: false,
	}
}

// Save persists the app data to disk
func (s *Storage) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal app data: %w", err)
	}

	if err := os.WriteFile(s.dataPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write app data: %w", err)
	}

	return nil
}

// GetUniqueID returns the machine's unique ID
func (s *Storage) GetUniqueID() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data.UniqueID
}

// GetConfigPath returns the config file path
func (s *Storage) GetConfigPath() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data.ConfigPath
}

// SetConfigPath sets the config file path
func (s *Storage) SetConfigPath(path string) error {
	s.mu.Lock()
	s.data.ConfigPath = path
	s.mu.Unlock()
	return s.Save()
}

// GetSchedulerState returns the scheduler state
func (s *Storage) GetSchedulerState() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data.SchedulerState
}

// SetSchedulerState sets the scheduler state
func (s *Storage) SetSchedulerState(state string) error {
	s.mu.Lock()
	s.data.SchedulerState = state
	s.mu.Unlock()
	return s.Save()
}

// GetZoomAPI returns the Zoom API settings
func (s *Storage) GetZoomAPI() ZoomAPISettings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data.ZoomAPI
}

// SetZoomAPI sets the Zoom API credentials
func (s *Storage) SetZoomAPI(clientID, clientSecret, accountID string) error {
	s.mu.Lock()
	s.data.ZoomAPI = ZoomAPISettings{
		Enabled:      clientID != "" && clientSecret != "" && accountID != "",
		ClientID:     clientID,
		ClientSecret: clientSecret,
		AccountID:    accountID,
	}
	s.mu.Unlock()
	return s.Save()
}

// GetVerboseMode returns whether verbose mode is enabled
func (s *Storage) GetVerboseMode() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data.VerboseMode
}

// SetVerboseMode sets verbose mode
func (s *Storage) SetVerboseMode(verbose bool) error {
	s.mu.Lock()
	s.data.VerboseMode = verbose
	s.mu.Unlock()
	return s.Save()
}

// SetLastStarted updates the last started timestamp
func (s *Storage) SetLastStarted(timestamp string) error {
	s.mu.Lock()
	s.data.LastStarted = timestamp
	s.mu.Unlock()
	return s.Save()
}

// GetAppData returns a copy of all app data
func (s *Storage) GetAppData() AppData {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data
}

// GetDataPath returns the path to the app data file
func (s *Storage) GetDataPath() string {
	return s.dataPath
}

// GetAppDataDir returns the app data directory
func (s *Storage) GetAppDataDir() string {
	return getAppDataDir()
}
