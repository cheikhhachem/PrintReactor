package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config represents the application configuration
type Config struct {
	ConverterPreferences map[string]string `json:"converterPreferences"` // fileType -> converterName
	AppSettings          AppSettings       `json:"appSettings"`
}

// AppSettings represents general application settings
type AppSettings struct {
	Theme            string `json:"theme"`            // "light", "dark", "system"
	Language         string `json:"language"`         // "en", "fr"
	DefaultPrinter   string `json:"defaultPrinter"`   // Last used printer
	AutoClearOnPrint bool   `json:"autoClearOnPrint"` // Auto clear completed items
}

// DefaultConfig returns a new config with default values
func DefaultConfig() *Config {
	return &Config{
		ConverterPreferences: make(map[string]string),
		AppSettings: AppSettings{
			Theme:            "system",
			Language:         "en",
			AutoClearOnPrint: false,
		},
	}
}

// GetConfigPath returns the path to the config file
// Uses ~/.config/printreactor/config.json on all platforms
func GetConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get user home directory: %w", err)
	}

	configDir := filepath.Join(homeDir, ".config", "printreactor")
	configFile := filepath.Join(configDir, "config.json")

	return configFile, nil
}

// Load reads the config from disk
func Load() (*Config, error) {
	configFile, err := GetConfigPath()
	if err != nil {
		return nil, err
	}

	// If config doesn't exist, return default config
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		return DefaultConfig(), nil
	}

	// Read config file
	data, err := os.ReadFile(configFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Parse JSON
	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Ensure maps are initialized
	if config.ConverterPreferences == nil {
		config.ConverterPreferences = make(map[string]string)
	}

	return &config, nil
}

// Save writes the config to disk
func Save(config *Config) error {
	configFile, err := GetConfigPath()
	if err != nil {
		return err
	}

	// Create config directory if it doesn't exist
	configDir := filepath.Dir(configFile)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Marshal to JSON with indentation
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// Write to file
	if err := os.WriteFile(configFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// SetConverterPreference sets the preferred converter for a file type
func (c *Config) SetConverterPreference(fileType string, converterName string) {
	if c.ConverterPreferences == nil {
		c.ConverterPreferences = make(map[string]string)
	}
	c.ConverterPreferences[fileType] = converterName
}

// GetConverterPreference returns the preferred converter for a file type
func (c *Config) GetConverterPreference(fileType string) (string, bool) {
	if c.ConverterPreferences == nil {
		return "", false
	}
	converter, ok := c.ConverterPreferences[fileType]
	return converter, ok
}
