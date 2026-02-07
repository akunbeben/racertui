package network

import (
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/google/uuid"
)

// ServerConfig configures the server
type ServerConfig struct {
	RoomCode   string
	RoomName   string
	MaxPlayers int
	Port       int
}

// Server is a TCP game server (room master)
type Server struct {
	listener     net.Listener
	players      map[string]*Player
	playersMu    sync.RWMutex
	roomCode     string
	roomName     string
	maxPlayers   int
	roomMasterID string
	onMessage    func(playerID string, msg *Message)
	onConnect    func(player *Player)
	onDisconnect func(playerID string)
	closed       bool
}

// Player represents a connected player
type Player struct {
	ID   string
	Name string
	Conn net.Conn
}

// NewServer creates a new game server
func NewServer(cfg ServerConfig, roomMasterName string) (*Server, error) {
	listener, err := net.Listen("tcp", "0.0.0.0:"+fmt.Sprintf("%d", cfg.Port))
	if err != nil {
		return nil, fmt.Errorf("listen: %w", err)
	}

	s := &Server{
		listener:   listener,
		players:    make(map[string]*Player),
		roomCode:   cfg.RoomCode,
		roomName:   cfg.RoomName,
		maxPlayers: cfg.MaxPlayers,
	}

	// Add room master as virtual player
	if roomMasterName != "" {
		roomMaster := &Player{
			ID:   uuid.New().String(),
			Name: roomMasterName,
			Conn: nil, // Virtual player, no connection
		}
		s.players[roomMaster.ID] = roomMaster
		s.roomMasterID = roomMaster.ID
	}

	return s, nil
}

// Addr returns the server address
func (s *Server) Addr() net.Addr {
	return s.listener.Addr()
}

// OnMessage sets the message handler
func (s *Server) OnMessage(fn func(playerID string, msg *Message)) {
	s.onMessage = fn
}

// OnConnect sets the connect handler
func (s *Server) OnConnect(fn func(player *Player)) {
	s.onConnect = fn
}

// OnDisconnect sets the disconnect handler
func (s *Server) OnDisconnect(fn func(playerID string)) {
	s.onDisconnect = fn
}

// Start begins accepting connections
func (s *Server) Start() {
	go s.acceptLoop()
}

func (s *Server) acceptLoop() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			if s.closed {
				return
			}
			continue
		}
		go s.handleConnection(conn)
	}
}

func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	// Wait for join message
	conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	msg, err := ReadMessage(conn)
	if err != nil {
		return
	}
	conn.SetReadDeadline(time.Time{})

	if msg.Type != MsgJoinRoom {
		Send(conn, MsgError, ErrorPayload{Code: "invalid_message", Message: "expected join_room"})
		return
	}

	// Parse payload - MsgJoinRoom.Payload is json.RawMessage
	if msg.Payload == nil {
		Send(conn, MsgError, ErrorPayload{Code: "invalid_payload", Message: "missing payload"})
		return
	}
	var payload JoinRoomPayload
	if err := json.Unmarshal(msg.Payload, &payload); err != nil {
		Send(conn, MsgError, ErrorPayload{Code: "invalid_payload", Message: err.Error()})
		return
	}

	playerName := payload.PlayerName
	if playerName == "" {
		playerName = "Anonymous"
	}

	// Check room capacity
	s.playersMu.Lock()
	if len(s.players) >= s.maxPlayers {
		s.playersMu.Unlock()
		Send(conn, MsgError, ErrorPayload{Code: "room_full", Message: "room is full"})
		return
	}

	player := &Player{
		ID:   uuid.New().String(),
		Name: playerName,
		Conn: conn,
	}
	s.players[player.ID] = player

	// Set room master if first player
	if s.roomMasterID == "" {
		s.roomMasterID = player.ID
	}
	s.playersMu.Unlock()

	// Notify room master about new player
	if s.onConnect != nil {
		s.onConnect(player)
	}

	// Send room joined
	Send(conn, MsgRoomJoined, RoomJoinedPayload{
		PlayerID: player.ID,
		Players:  s.getPlayerList(),
	})

	// Broadcast player joined
	s.Broadcast(MsgPlayerJoined, PlayerJoinedPayload{Player: PlayerInfo{ID: player.ID, Name: player.Name}}, player.ID)

	// Message loop
	for {
		msg, err := ReadMessage(conn)
		if err != nil {
			break
		}

		if s.onMessage != nil {
			s.onMessage(player.ID, msg)
		}
	}

	// Cleanup
	s.playersMu.Lock()
	delete(s.players, player.ID)
	s.playersMu.Unlock()

	// Notify room master about player leaving
	if s.onDisconnect != nil {
		s.onDisconnect(player.ID)
	}

	s.Broadcast(MsgPlayerLeft, PlayerLeftPayload{PlayerID: player.ID}, "")
}

// Broadcast sends a message to all players except excludeID
func (s *Server) Broadcast(msgType MessageType, payload interface{}, excludeID string) {
	s.playersMu.RLock()
	defer s.playersMu.RUnlock()

	for id, player := range s.players {
		if id != excludeID && player.Conn != nil {
			Send(player.Conn, msgType, payload)
		}
	}
}

// BroadcastAll sends to all players
func (s *Server) BroadcastAll(msgType MessageType, payload interface{}) {
	s.Broadcast(msgType, payload, "")
}

// PlayerCount returns current player count
func (s *Server) PlayerCount() int {
	s.playersMu.RLock()
	defer s.playersMu.RUnlock()
	return len(s.players)
}

// GetPlayers returns all players
func (s *Server) GetPlayers() []*Player {
	s.playersMu.RLock()
	defer s.playersMu.RUnlock()
	result := make([]*Player, 0, len(s.players))
	for _, p := range s.players {
		result = append(result, p)
	}
	return result
}

func (s *Server) getPlayerList() []PlayerInfo {
	s.playersMu.RLock()
	defer s.playersMu.RUnlock()
	result := make([]PlayerInfo, 0, len(s.players))
	for _, p := range s.players {
		// Include all players (including room master with nil Conn)
		result = append(result, PlayerInfo{ID: p.ID, Name: p.Name})
	}
	return result
}

// Close shuts down the server and all player connections
func (s *Server) Close() error {
	s.playersMu.Lock()
	if s.closed {
		s.playersMu.Unlock()
		return nil
	}
	s.closed = true

	// Close all player connections first
	for _, player := range s.players {
		player.Conn.Close()
	}
	s.players = make(map[string]*Player)
	s.playersMu.Unlock()

	// Close the listener
	return s.listener.Close()
}
