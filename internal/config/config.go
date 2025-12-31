package config

import (
	"encoding/json"
	"os"
)

// ClassSchedule represents a single class
type ClassSchedule struct {
	Day       string `json:"day"`
	Time      string `json:"time"`
	Subject   string `json:"subject"`
	Link      string `json:"link"`
	IsEnabled bool   `json:"is_enabled"`
}

// ZoomAPIConfig holds Zoom API OAuth configuration
type ZoomAPIConfig struct {
	Enabled      bool                   `json:"enabled"`
	ClientID     string                 `json:"client_id"`
	ClientSecret string                 `json:"client_secret"`
	AccountID    string                 `json:"account_id"`
	UserID       string                 `json:"user_id"`
	AccessToken  string                 `json:"access_token"`
	TokenExpiry  string                 `json:"token_expiry"`
	OAuthTokens  map[string]interface{} `json:"oauth_tokens,omitempty"`
}

// Config holds all configuration
type Config struct {
	Classes     []ClassSchedule `json:"classes"`
	DefaultLink string          `json:"default_link"`
	QuantumLink string          `json:"quantum_link"`
	ZoomAPI     ZoomAPIConfig   `json:"zoom_api"`
}

// DefaultConfigPath is the default config file name
const DefaultConfigPath = "class_config.json"

// LoadConfig loads configuration from the default path
func LoadConfig() Config {
	return LoadConfigFromPath(DefaultConfigPath)
}

// LoadConfigFromPath loads configuration from a specific path
func LoadConfigFromPath(path string) Config {
	config := Config{
		Classes:     getDefaultSchedule(),
		DefaultLink: "", // You'll need to add your default Zoom link
		QuantumLink: "", // You'll need to add your quantum class link if different
		ZoomAPI: ZoomAPIConfig{
			Enabled:      false, // Disabled by default
			ClientID:     "",    // Add your Zoom OAuth Client ID
			ClientSecret: "",    // Add your Zoom OAuth Client Secret
			AccountID:    "",    // Add your Zoom Account ID
			UserID:       "",    // Will be automatically populated
			AccessToken:  "",    // Will be automatically populated
			TokenExpiry:  "",    // Will be automatically populated
		},
	}

	// Try to load from config file
	if data, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(data, &config); err != nil {
			// Silently use default config if parse fails
		}
	} else {
		// Save default config to the path
		SaveConfigToPath(config, path)
	}

	return config
}

// SaveConfig saves configuration to the default file
func SaveConfig(config Config) {
	SaveConfigToPath(config, DefaultConfigPath)
}

// SaveConfigToPath saves configuration to a specific path
func SaveConfigToPath(config Config, path string) {
	data, _ := json.MarshalIndent(config, "", "  ")
	os.WriteFile(path, data, 0644)
}

// getDefaultSchedule returns the default class schedule
func getDefaultSchedule() []ClassSchedule {
	return []ClassSchedule{
		// Monday
		{"Monday", "10:00", "CSE312 DKJ", "", true},
		{"Monday", "11:05", "IEG311 LNS", "", true},
		{"Monday", "12:05", "CSE311 GTV", "", true},
		{"Monday", "14:00", "IEG311 LNS", "", true},
		{"Monday", "15:00", "CSS311 LAB Set III JPM (2 hrs)", "", true},

		// Tuesday
		{"Tuesday", "09:00", "CSS311 JPM", "", true},
		{"Tuesday", "10:00", "IHS313 MCD", "", true},
		{"Tuesday", "11:05", "IHS311 PRS", "", true},

		// Wednesday
		{"Wednesday", "09:00", "CSE311 LAB GTV (2 hrs)", "", true},
		{"Wednesday", "11:05", "IHS312 RGT", "", true},
		{"Wednesday", "12:05", "IEG311 LNS", "", true},
		{"Wednesday", "14:00", "IMA311 SKA", "", true},
		{"Wednesday", "15:00", "CSE312 DKJ", "", true},

		// Thursday
		{"Thursday", "09:00", "CSE312", "", true},
		{"Thursday", "10:00", "CSE311 GTV", "", true},
		{"Thursday", "11:05", "IEG311 LAB LNS (2 hrs)", "", true},
		{"Thursday", "14:00", "CSE311 GTV", "", true},
		{"Thursday", "15:00", "CSS311 JPM", "", true},
		{"Thursday", "16:00", "IMA311 SKA", "", true},

		// Friday
		{"Friday", "09:00", "CSS311 JPM", "", true},
		{"Friday", "10:00", "CSE312 LAB DKJ (2 hrs)", "", true},
		{"Friday", "12:05", "IMA311 SKA", "", true},

		// Saturday - no classes
	}
}
