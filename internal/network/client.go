package network

import (
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"time"
)

type Client struct {
	conn       net.Conn
	playerID   string
	playerName string
	players    []PlayerInfo
	onMessage  func(msg *Message)
	closed     bool
	mu         sync.Mutex
}

func NewClient(addr string, playerName string) (*Client, error) {
	conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}

	c := &Client{
		conn:       conn,
		playerName: playerName,
	}

	if err := Send(conn, MsgJoinRoom, JoinRoomPayload{PlayerName: playerName}); err != nil {
		conn.Close()
		return nil, fmt.Errorf("send join: %w", err)
	}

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
			return nil, fmt.Errorf("server error: parse failed")
		}
		return nil, fmt.Errorf("server error: %s", payload.Message)
	}

	if msg.Type != MsgRoomJoined {
		conn.Close()
		return nil, fmt.Errorf("unexpected response: %s", msg.Type)
	}

	var payload RoomJoinedPayload
	if err := json.Unmarshal(msg.Payload, &payload); err != nil {
		return nil, fmt.Errorf("parse room_joined: %w", err)
	}
	c.playerID = payload.PlayerID
	c.players = payload.Players

	return c, nil
}

func (c *Client) PlayerID() string                { return c.playerID }
func (c *Client) Players() []PlayerInfo           { return c.players }
func (c *Client) OnMessage(fn func(msg *Message)) { c.onMessage = fn }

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

func (c *Client) Send(msgType MessageType, payload interface{}) error {
	return Send(c.conn, msgType, payload)
}

func (c *Client) SendProgress(position, correct, incorrect int, wpm float64) error {
	return c.Send(MsgPlayerProgress, PlayerProgressPayload{
		PlayerID:  c.playerID,
		Position:  position,
		Correct:   correct,
		Incorrect: incorrect,
		WPM:       wpm,
	})
}

func (c *Client) SendFinished(wpm, accuracy float64) error {
	return c.Send(MsgPlayerFinished, PlayerFinishedPayload{
		PlayerID: c.playerID,
		WPM:      wpm,
		Accuracy: accuracy,
	})
}

func (c *Client) Close() error {
	c.closed = true
	return c.conn.Close()
}
