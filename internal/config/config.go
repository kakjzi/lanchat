package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/kakjzi/lanchat/internal/protocol"
)

type Config struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	TCPPort  int    `json:"tcp_port"`
	DBPath   string `json:"db_path"`
	TeamKey  string `json:"-"` // never persisted
}

// Dir returns ~/.lanchat/, creating it if needed.
func Dir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, ".lanchat")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	return dir, nil
}

func configPath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

// Load reads config from ~/.lanchat/config.json. Returns defaults if not found.
func Load() (*Config, error) {
	cfg := &Config{
		TCPPort: protocol.DefaultTCPPort,
	}

	dir, err := Dir()
	if err != nil {
		return nil, err
	}
	cfg.DBPath = filepath.Join(dir, "data.db")

	path, err := configPath()
	if err != nil {
		return cfg, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, err
	}

	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	// Ensure DB path is always under ~/.lanchat/
	cfg.DBPath = filepath.Join(dir, "data.db")
	return cfg, nil
}

// Save writes config to ~/.lanchat/config.json.
func (c *Config) Save() error {
	path, err := configPath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}
