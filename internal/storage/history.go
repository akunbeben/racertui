package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/akunbeben/racertui/internal/game"
	"github.com/google/uuid"
)

const (
	maxHistorySize = 100
	configDir      = ".racertui"
	historyFile    = "history.json"
)

// History manages game result storage
type History struct {
	path    string
	Results []GameResult `json:"results"`
}

// NewHistory creates or loads history from default location
func NewHistory() (*History, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	dir := filepath.Join(home, configDir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	h := &History{
		path:    filepath.Join(dir, historyFile),
		Results: make([]GameResult, 0),
	}

	// Load existing if present
	if data, err := os.ReadFile(h.path); err == nil {
		if err := json.Unmarshal(data, &h.Results); err != nil {
			return nil, fmt.Errorf("failed to parse history file: %w", err)
		}
	}

	return h, nil
}

// SaveSinglePlayer saves a single player game result
func (h *History) SaveSinglePlayer(stats game.Stats) error {
	result := GameResult{
		ID:          uuid.New().String(),
		Mode:        "singleplayer",
		PlayedAt:    time.Now(),
		DurationSec: stats.Duration.Seconds(),
		WPM:         stats.WPM,
		Accuracy:    stats.Accuracy,
	}

	h.Results = append([]GameResult{result}, h.Results...)

	// Prune if too large
	if len(h.Results) > maxHistorySize {
		h.Results = h.Results[:maxHistorySize]
	}

	return h.save()
}

// SaveMultiplayer saves a multiplayer game result
func (h *History) SaveMultiplayer(stats game.Stats, roomCode string, position int, players []PlayerResult) error {
	result := GameResult{
		ID:           uuid.New().String(),
		Mode:         "multiplayer",
		RoomCode:     roomCode,
		PlayedAt:     time.Now(),
		DurationSec:  stats.Duration.Seconds(),
		WPM:          stats.WPM,
		Accuracy:     stats.Accuracy,
		Position:     position,
		TotalPlayers: len(players),
		Players:      players,
	}

	h.Results = append([]GameResult{result}, h.Results...)

	if len(h.Results) > maxHistorySize {
		h.Results = h.Results[:maxHistorySize]
	}

	return h.save()
}

// GetRecent returns the most recent N results
func (h *History) GetRecent(n int) []GameResult {
	if n > len(h.Results) {
		n = len(h.Results)
	}
	return h.Results[:n]
}

func (h *History) save() error {
	data, err := json.MarshalIndent(h.Results, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(h.path, data, 0644)
}
