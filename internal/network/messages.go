package network

import (
	"encoding/json"
)

// MessageType identifies the type of network message
type MessageType string

const (
	// Client -> Server
	MsgJoinRoom       MessageType = "join_room"
	MsgPlayerProgress MessageType = "player_progress"
	MsgPlayerFinished MessageType = "player_finished"
	MsgHeartbeat      MessageType = "heartbeat"

	// Server -> Client
	MsgRoomJoined   MessageType = "room_joined"
	MsgPlayerJoined MessageType = "player_joined"
	MsgPlayerLeft   MessageType = "player_left"
	MsgGameStart    MessageType = "game_start"
	MsgGameState    MessageType = "game_state"
	MsgGameEnd      MessageType = "game_end"
	MsgError        MessageType = "error"
)

// Message is the base network message
type Message struct {
	Type    MessageType     `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// JoinRoomPayload is sent when joining a room
type JoinRoomPayload struct {
	PlayerName string `json:"player_name"`
}

// RoomJoinedPayload confirms successful join
type RoomJoinedPayload struct {
	PlayerID string       `json:"player_id"`
	Players  []PlayerInfo `json:"players"`
}

// PlayerInfo describes a player in the room
type PlayerInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// PlayerJoinedPayload announces new player
type PlayerJoinedPayload struct {
	Player PlayerInfo `json:"player"`
}

// PlayerLeftPayload announces player departure
type PlayerLeftPayload struct {
	PlayerID string `json:"player_id"`
}

// GameStartPayload starts the game
type GameStartPayload struct {
	Text      string `json:"text"`
	Countdown int    `json:"countdown"` // seconds
}

// PlayerProgressPayload updates typing progress
type PlayerProgressPayload struct {
	PlayerID  string  `json:"player_id"`
	Position  int     `json:"position"`
	Correct   int     `json:"correct"`
	Incorrect int     `json:"incorrect"`
	WPM       float64 `json:"wpm"`
}

// GameStatePayload broadcasts all player states
type GameStatePayload struct {
	Players []PlayerProgressPayload `json:"players"`
}

// PlayerFinishedPayload announces completion
type PlayerFinishedPayload struct {
	PlayerID string  `json:"player_id"`
	WPM      float64 `json:"wpm"`
	Accuracy float64 `json:"accuracy"`
}

// GameEndPayload ends the game with results
type GameEndPayload struct {
	Results []PlayerResultPayload `json:"results"`
}

// PlayerResultPayload is final player result
type PlayerResultPayload struct {
	PlayerID string  `json:"player_id"`
	Name     string  `json:"name"`
	Position int     `json:"position"`
	WPM      float64 `json:"wpm"`
	Accuracy float64 `json:"accuracy"`
	Finished bool    `json:"finished"`
}

// ErrorPayload sends error message
type ErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
