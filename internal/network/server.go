package network

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"sync"
	"time"

	"github.com/google/uuid"
)

// ServerConfig holds configuration for the TCP server
type ServerConfig struct {
	Port int
	// Add other config fields if necessary, e.g., MaxPlayers
}

// Client represents a connected player
type Client struct {
	Conn net.Conn
	ID   string
	Name string
}

// Server acts as the Room Master
type Server struct {
	cfg      ServerConfig
	listener net.Listener
	clients  map[string]*Client
	mu       sync.RWMutex
	quit     chan struct{}
}

// NewServer creates a new TCP server instance
func NewServer(cfg ServerConfig) *Server {
	return &Server{
		cfg:     cfg,
		clients: make(map[string]*Client),
		quit:    make(chan struct{}),
	}
}

// Start begins listening for incoming connections
func (s *Server) Start() error {
	addr := fmt.Sprintf(":%d", s.cfg.Port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", addr, err)
	}
	s.listener = ln

	log.Printf("Room Master listening on %s", addr)

	for {
		conn, err := ln.Accept()
		if err != nil {
			select {
			case <-s.quit:
				return nil
			default:
				log.Printf("Error accepting connection: %v", err)
				continue
			}
		}

		go s.handleConnection(conn)
	}
}

// handleConnection manages the lifecycle of a client connection
func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	// 1. Handshake Phase
	// Set a deadline for the handshake to prevent hanging connections
	conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	msg, err := ReadMessage(conn)
	if err != nil {
		log.Printf("Handshake read error: %v", err)
		return
	}
	conn.SetReadDeadline(time.Time{}) // Clear deadline

	if msg.Type != MsgJoinRoom {
		log.Printf("Unexpected handshake message type: %s", msg.Type)
		Send(conn, MsgError, ErrorPayload{
			Code:    "INVALID_HANDSHAKE",
			Message: fmt.Sprintf("Expected %s, got %s", MsgJoinRoom, msg.Type),
		})
		return
	}

	var joinPayload JoinRoomPayload
	if err := json.Unmarshal(msg.Payload, &joinPayload); err != nil {
		log.Printf("Invalid join payload: %v", err)
		Send(conn, MsgError, ErrorPayload{
			Code:    "INVALID_PAYLOAD",
			Message: "Invalid join payload structure",
		})
		return
	}

	// Create new client
	playerID := uuid.New().String()
	client := &Client{
		Conn: conn,
		ID:   playerID,
		Name: joinPayload.PlayerName,
	}

	// Register client safely
	s.mu.Lock()
	s.clients[playerID] = client

	// Prepare list of existing players for the new client
	existingPlayers := make([]PlayerInfo, 0, len(s.clients))
	for _, c := range s.clients {
		existingPlayers = append(existingPlayers, PlayerInfo{
			ID:   c.ID,
			Name: c.Name,
		})
	}
	s.mu.Unlock()

	// 2. Send success response (RoomJoined)
	err = Send(conn, MsgRoomJoined, RoomJoinedPayload{
		PlayerID: playerID,
		Players:  existingPlayers,
	})
	if err != nil {
		log.Printf("Failed to send room_joined to %s: %v", playerID, err)
		return
	}

	// 3. Broadcast new player to existing clients
	// We exclude the new player since they already got the list
	s.Broadcast(MsgPlayerJoined, PlayerJoinedPayload{
		Player: PlayerInfo{
			ID:   playerID,
			Name: joinPayload.PlayerName,
		},
	}, playerID)

	log.Printf("Player joined: %s (%s)", joinPayload.PlayerName, playerID)

	// 4. Message Loop
	defer func() {
		s.mu.Lock()
		delete(s.clients, playerID)
		s.mu.Unlock()

		// Notify others that player left
		s.Broadcast(MsgPlayerLeft, PlayerLeftPayload{PlayerID: playerID}, "")
		log.Printf("Player left: %s (%s)", joinPayload.PlayerName, playerID)
	}()

	for {
		msg, err := ReadMessage(conn)
		if err != nil {
			if err != io.EOF {
				log.Printf("Read error from %s: %v", playerID, err)
			}
			return
		}

		// Here we would handle game-specific messages from the client
		// For now, we just log them or ignore them as per the current task scope.
		// If needed, we can implement specific handlers or relay logic here.
		// E.g., relaying chat or game progress.

		// For example, if we receive progress updates, we might broadcast them
		if msg.Type == MsgPlayerProgress {
			var progress PlayerProgressPayload
			if err := json.Unmarshal(msg.Payload, &progress); err == nil {
				// Ensure the ID matches the sender to prevent spoofing
				progress.PlayerID = playerID
				s.Broadcast(MsgPlayerProgress, progress, playerID)
			}
		} else if msg.Type == MsgPlayerFinished {
			var finished PlayerFinishedPayload
			if err := json.Unmarshal(msg.Payload, &finished); err == nil {
				finished.PlayerID = playerID
				s.Broadcast(MsgPlayerFinished, finished, playerID)
			}
		}
	}
}

// Broadcast sends a message to all connected clients, optionally excluding one
func (s *Server) Broadcast(msgType MessageType, payload interface{}, excludeID string) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for id, client := range s.clients {
		if id == excludeID {
			continue
		}

		if err := Send(client.Conn, msgType, payload); err != nil {
			// In a real server, we might want to disconnect the client if sending fails repeatedly
			log.Printf("Failed to broadcast to %s: %v", id, err)
		}
	}
}

// Close shuts down the server
func (s *Server) Close() error {
	close(s.quit)
	if s.listener != nil {
		return s.listener.Close()
	}

	// Close all client connections
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, client := range s.clients {
		client.Conn.Close()
	}

	return nil
}
