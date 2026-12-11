package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// Config holds persisted settings and the API key.
type Config struct {
	APIKey string `json:"api_key,omitempty"`
	Source string `json:"source,omitempty"`
	Dest   string `json:"dest,omitempty"`

	path string // where this config was loaded from / should be saved to
}

// configPath returns the location of the config file, honouring XDG_CONFIG_HOME.
func configPath() string {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			home = "."
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "ukrailtui", "config.json")
}

// LoadConfig reads the config file (if present) and applies the NATRAIL_API
// environment variable, which takes precedence over the stored key.
func LoadConfig() (*Config, error) {
	c := &Config{path: configPath()}

	if data, err := os.ReadFile(c.path); err == nil {
		if err := json.Unmarshal(data, c); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}

	if env := strings.TrimSpace(os.Getenv("NATRAIL_API")); env != "" {
		c.APIKey = env
	}

	c.Source = strings.ToUpper(strings.TrimSpace(c.Source))
	c.Dest = strings.ToUpper(strings.TrimSpace(c.Dest))
	return c, nil
}

// Save persists the last-searched journey (and any key loaded from file) to disk.
func (c *Config) Save() error {
	if c.path == "" {
		c.path = configPath()
	}
	if err := os.MkdirAll(filepath.Dir(c.path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(c.path, data, 0o600)
}
