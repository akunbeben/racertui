package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	PlayerName  string `json:"player_name"`
	FirebaseURL string `json:"firebase_url"`
	WordCount   int    `json:"word_count"`
	MaxPlayers  int    `json:"max_players"`
	LocalMode   bool   `json:"local_mode"`
}

func DefaultConfig() *Config {
	return &Config{
		WordCount:  20,
		MaxPlayers: 8,
	}
}

func Load() (*Config, error) {
	home, _ := os.UserHomeDir()
	path := filepath.Join(home, ".racertui", "config.json")
	data, _ := os.ReadFile(path)
	cfg := DefaultConfig()
	json.Unmarshal(data, &cfg)
	return cfg, nil
}

func (c *Config) Save() error {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".racertui")
	os.MkdirAll(dir, 0755)
	data, _ := json.MarshalIndent(c, "", "  ")
	return os.WriteFile(filepath.Join(dir, "config.json"), data, 0644)
}
