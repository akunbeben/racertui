package storage

import "time"

// GameResult stores the result of a completed game
type GameResult struct {
	ID           string         `json:"id"`
	Mode         string         `json:"mode"` // "singleplayer" or "multiplayer"
	RoomCode     string         `json:"room_code,omitempty"`
	PlayedAt     time.Time      `json:"played_at"`
	DurationSec  float64        `json:"duration_sec"`
	WPM          float64        `json:"wpm"`
	Accuracy     float64        `json:"accuracy"`
	Position     int            `json:"position,omitempty"`
	TotalPlayers int            `json:"total_players,omitempty"`
	Players      []PlayerResult `json:"players,omitempty"`
}

// PlayerResult stores individual player result in multiplayer
type PlayerResult struct {
	Name     string  `json:"name"`
	WPM      float64 `json:"wpm"`
	Accuracy float64 `json:"accuracy"`
	Position int     `json:"position"`
	Finished bool    `json:"finished"`
}
