package network

import (
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"time"
)

// Client connects to a game server
type Client struct {
	conn       net.Conn
	playerID   string
	playerName string
	players    []PlayerInfo
	onMessage  func(msg *Message)
	closed     bool
	mu         sync.Mutex
}

// NewClient creates a new game client
func NewClient(addr string, playerName string) (*Client, error) {
	conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}

	c := &Client{
		conn:       conn,
		playerName: playerName,
	}

	// Send join request
	if err := Send(conn, MsgJoinRoom, JoinRoomPayload{PlayerName: playerName}); err != nil {
		conn.Close()
		return nil, fmt.Errorf("send join: %w", err)
	}

	// Wait for response
	conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	msg, err := ReadMessage(conn)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("read response: %w", err)
	}
	conn.SetReadDeadline(time.Time{})

	if msg.Type == MsgError {
		conn.Close()
		var payload ErrorPayload
		if err := json.Unmarshal(msg.Payload, &payload); err != nil {
			return nil, fmt.Errorf("parse error: %w", err)
		}
		return nil, fmt.Errorf("server error: %s", payload.Message)
	}

	if msg.Type != MsgRoomJoined {
		conn.Close()
		return nil, fmt.Errorf("unexpected response: %s", msg.Type)
	}

	// Parse response
	var roomPayload RoomJoinedPayload
	if err := json.Unmarshal(msg.Payload, &roomPayload); err != nil {
		conn.Close()
		return nil, fmt.Errorf("parse room joined: %w", err)
	}

	c.playerID = roomPayload.PlayerID
	c.players = roomPayload.Players

	return c, nil
}

// PlayerID returns this client's player ID
func (c *Client) PlayerID() string {
	return c.playerID
}

// Players returns the list of players
func (c *Client) Players() []PlayerInfo {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.players
}

// OnMessage sets the message handler
func (c *Client) OnMessage(fn func(msg *Message)) {
	c.onMessage = fn
}

// Start begins listening for messages
func (c *Client) Start() {
	go c.readLoop()
}

func (c *Client) readLoop() {
	for {
		msg, err := ReadMessage(c.conn)
		if err != nil {
			if c.closed {
				return
			}
			if c.onMessage != nil {
				c.onMessage(&Message{Type: MsgError, Payload: json.RawMessage(`{"code":"connection_lost","message":"connection to server lost"}`)})
			}
			return
		}

		// Handle player list updates
		c.mu.Lock()
		switch msg.Type {
		case MsgPlayerJoined:
			var payload PlayerJoinedPayload
			if err := json.Unmarshal(msg.Payload, &payload); err == nil {
				c.players = append(c.players, payload.Player)
			}
		case MsgPlayerLeft:
			var payload PlayerLeftPayload
			if err := json.Unmarshal(msg.Payload, &payload); err == nil {
				for i, p := range c.players {
					if p.ID == payload.PlayerID {
						c.players = append(c.players[:i], c.players[i+1:]...)
						break
					}
				}
			}
		}
		c.mu.Unlock()

		if c.onMessage != nil {
			c.onMessage(msg)
		}
	}
}

// Send sends a message to the server
func (c *Client) Send(msgType MessageType, payload interface{}) error {
	return Send(c.conn, msgType, payload)
}

// SendProgress sends progress update
func (c *Client) SendProgress(position, correct, incorrect int, wpm float64) error {
	return c.Send(MsgPlayerProgress, PlayerProgressPayload{
		PlayerID:  c.playerID,
		Position:  position,
		Correct:   correct,
		Incorrect: incorrect,
		WPM:       wpm,
	})
}

// SendFinished sends completion message
func (c *Client) SendFinished(wpm, accuracy float64) error {
	return c.Send(MsgPlayerFinished, PlayerFinishedPayload{
		PlayerID: c.playerID,
		WPM:      wpm,
		Accuracy: accuracy,
	})
}

// Close disconnects from the server
func (c *Client) Close() error {
	c.closed = true
	return c.conn.Close()
}
