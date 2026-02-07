package tui

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net"
	"os"
	"time"

	"github.com/akunbeben/racertui/internal/config"
	"github.com/akunbeben/racertui/internal/game"
	"github.com/akunbeben/racertui/internal/network"
	"github.com/akunbeben/racertui/internal/signaling"
	"github.com/akunbeben/racertui/internal/storage"
	tea "github.com/charmbracelet/bubbletea"
)

var randomNames = []string{
	"Speedy", "Ninja", "Flash", "Bolt", "Rocket",
	"Typer", "Keymaster", "Finger", "Swift", "Racer",
	"Hunter", "Shadow", "Blaze", "Thunder", "Storm",
	"Viper", "Cobra", "Eagle", "Falcon", "Hawk",
}

func generateRandomName() string {
	rand.Seed(time.Now().UnixNano())
	return randomNames[rand.Intn(len(randomNames))] + fmt.Sprintf("%d", rand.Intn(1000))
}

// refreshMsg triggers a UI refresh
type refreshMsg struct{}

// Screen represents different app screens
type Screen int

const (
	ScreenMenu Screen = iota
	ScreenSinglePlayer
	ScreenMultiplayerMenu
	ScreenCreateRoom
	ScreenJoinRoom
	ScreenLobby
	ScreenMultiplayerGame
	ScreenResults
)

// App is the main application model
type App struct {
	screen     Screen
	menuCursor int
	menuItems  []string
	width      int
	height     int
	quitting   bool

	// Game state
	gameModel    *GameModel
	resultsModel *ResultsModel
	lastStats    game.Stats

	// Multiplayer state
	firebase           *signaling.Firebase
	firebaseConfigured bool
	localMode          bool
	server             *network.Server
	client             *network.Client
	roomCode           string
	roomName           string
	playerID           string
	playerName         string
	multiplayerGame    *MultiplayerGameModel
	lobbyModel         *LobbyModel
	joinModel          *JoinRoomModel
	multiplayerMenu    *MultiplayerMenuModel
	historyModel       *HistoryModel

	// Storage
	history *storage.History
}

// NewApp creates a new application
func NewApp() *App {
	cfg, _ := config.Load()

	fb := signaling.NewFirebase(cfg.FirebaseURL)
	fbConfigured := cfg.FirebaseURL != ""

	// Auto-detect local mode
	localMode := !fbConfigured

	h, _ := storage.NewHistory()

	// Set default player name if not configured
	playerName := cfg.PlayerName
	if playerName == "" {
		playerName = generateRandomName()
	}

	return &App{
		screen:             ScreenMenu,
		menuItems:          []string{"Single Player", "Multiplayer", "History", "Quit"},
		firebase:           fb,
		firebaseConfigured: fbConfigured,
		localMode:          localMode,
		playerName:         playerName,
		history:            h,
	}
}

// Init implements tea.Model
func (a *App) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return a.handleKeyPress(msg)
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
	case refreshMsg:
		// Trigger re-render by returning nil, but continue timer if in lobby
		if a.screen == ScreenLobby {
			return a, tea.Tick(time.Second, func(t time.Time) tea.Msg {
				return refreshMsg{}
			})
		}
	}
	return a, nil
}

func (a *App) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Global quit
	if msg.String() == "ctrl+c" {
		a.quitting = true
		a.cleanupMultiplayer()
		return a, tea.Quit
	}

	switch a.screen {
	case ScreenMenu:
		return a.handleMenuInput(msg)
	case ScreenSinglePlayer:
		return a.handleGameInput(msg)
	case ScreenMultiplayerMenu:
		return a.handleMultiplayerMenuInput(msg)
	case ScreenCreateRoom:
		return a.handleCreateRoomInput(msg)
	case ScreenJoinRoom:
		return a.handleJoinRoomInput(msg)
	case ScreenLobby:
		return a.handleLobbyInput(msg)
	case ScreenMultiplayerGame:
		return a.handleMultiplayerGameInput(msg)
	case ScreenResults:
		return a.handleResultsInput(msg)
	}
	return a, nil
}

func (a *App) handleMenuInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		a.quitting = true
		return a, tea.Quit
	case "up", "k":
		if a.menuCursor > 0 {
			a.menuCursor--
		}
	case "down", "j":
		if a.menuCursor < len(a.menuItems)-1 {
			a.menuCursor++
		}
	case "enter":
		return a.selectMenuItem()
	}
	return a, nil
}

func (a *App) selectMenuItem() (tea.Model, tea.Cmd) {
	switch a.menuCursor {
	case 0: // Single Player
		a.gameModel = NewGameModel(20)
		a.screen = ScreenSinglePlayer
	case 1: // Multiplayer
		a.multiplayerMenu = NewMultiplayerMenuModel()
		a.screen = ScreenMultiplayerMenu
	case 2: // History
		a.historyModel = NewHistoryModel(a.history)
		a.screen = ScreenMenu
	case 3: // Quit
		a.quitting = true
		return a, tea.Quit
	}
	return a, nil
}

func (a *App) handleGameInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	finished, cmd := a.gameModel.Update(msg)
	if finished && a.gameModel.IsFinished() {
		a.lastStats = a.gameModel.Stats()
		a.resultsModel = NewResultsModel(a.lastStats)
		a.screen = ScreenResults

		// Save to history
		if a.history != nil {
			a.history.SaveSinglePlayer(a.lastStats)
		}
	} else if finished {
		a.screen = ScreenMenu
	}
	return a, cmd
}

func (a *App) handleResultsInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if a.resultsModel.Update(msg) {
		a.screen = ScreenMenu
	}
	return a, nil
}

func (a *App) handleMultiplayerMenuInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if a.multiplayerMenu == nil {
		a.screen = ScreenMenu
		return a, nil
	}

	selected, back := a.multiplayerMenu.Update(msg)
	if back {
		a.screen = ScreenMenu
	} else if selected == 0 {
		// Create Room
		a.createRoom()
	} else if selected == 1 {
		// Join Room
		a.joinModel = NewJoinRoomModel(a.localMode)
		a.screen = ScreenJoinRoom
	}
	return a, nil
}

func (a *App) handleCreateRoomInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	return a, nil
}

func (a *App) handleJoinRoomInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	code, address, name, cancel, cmd := a.joinModel.Update(msg)
	if cancel {
		a.screen = ScreenMultiplayerMenu
	} else if code != "" && name != "" {
		a.playerName = name
		a.joinRoomByCode(code)
	} else if address != "" && name != "" {
		a.playerName = name
		a.joinRoomByAddress(address)
	}
	return a, cmd
}

func (a *App) handleLobbyInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if a.lobbyModel == nil {
		a.screen = ScreenMultiplayerMenu
		return a, nil
	}

	start, leave := a.lobbyModel.Update(msg)
	if leave {
		a.leaveRoom()
		a.screen = ScreenMultiplayerMenu
		return a, nil
	} else if start {
		a.startMultiplayerGame()
		return a, nil
	}

	// Auto-refresh lobby every 500ms to show updated player list
	return a, tea.Tick(time.Millisecond*500, func(t time.Time) tea.Msg {
		return refreshMsg{}
	})
}

func (a *App) handleMultiplayerGameInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if a.multiplayerGame == nil {
		a.screen = ScreenLobby
		return a, nil
	}

	finished, progress := a.multiplayerGame.Update(msg)

	// Send progress to server
	if a.server != nil {
		a.server.BroadcastAll(network.MsgGameState, network.GameStatePayload{
			Players: []network.PlayerProgressPayload{progress},
		})
	} else if a.client != nil {
		a.client.SendProgress(progress.Position, progress.Correct, progress.Incorrect, progress.WPM)
	}

	if finished {
		a.finishMultiplayerGame()
	}
	return a, nil
}

// Multiplayer helper methods

func (a *App) createRoom() {
	// Ensure playerName is set
	if a.playerName == "" {
		a.playerName = generateRandomName()
	}

	a.roomCode = signaling.GenerateRoomCode()
	a.roomName = a.playerName + "'s Room"

	// Start TCP server
	server, err := network.NewServer(network.ServerConfig{
		RoomCode:   a.roomCode,
		RoomName:   a.roomName,
		MaxPlayers: 8,
		Port:       0,
	}, a.playerName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create server: %v\n", err)
		a.screen = ScreenMultiplayerMenu
		return
	}

	a.server = server

	// Set up message handler for server to track players
	a.server.OnMessage(func(playerID string, msg *network.Message) {
		switch msg.Type {
		case network.MsgPlayerProgress:
			var payload network.PlayerProgressPayload
			if err := json.Unmarshal(msg.Payload, &payload); err == nil {
				if a.multiplayerGame != nil {
					a.multiplayerGame.UpdatePlayerState(payload)
				}
				// Broadcast to all other players
				a.server.Broadcast(network.MsgGameState, network.GameStatePayload{
					Players: []network.PlayerProgressPayload{payload},
				}, playerID)
			}
		case network.MsgPlayerFinished:
			var payload network.PlayerFinishedPayload
			if err := json.Unmarshal(msg.Payload, &payload); err == nil {
				if a.multiplayerGame != nil {
					a.multiplayerGame.SetPlayerFinished(payload.PlayerID, 0) // Position calculated later
				}
			}
		}
	})

	// Set up connect/disconnect handlers to update lobby
	a.server.OnConnect(func(player *network.Player) {
		if a.lobbyModel != nil {
			// Convert []*Player to []PlayerInfo
			players := a.server.GetPlayers()
			playerInfos := make([]network.PlayerInfo, len(players))
			for i, p := range players {
				playerInfos[i] = network.PlayerInfo{ID: p.ID, Name: p.Name}
			}
			a.lobbyModel.SetPlayers(playerInfos)
		}
	})

	a.server.OnDisconnect(func(playerID string) {
		if a.lobbyModel != nil {
			// Convert []*Player to []PlayerInfo
			players := a.server.GetPlayers()
			playerInfos := make([]network.PlayerInfo, len(players))
			for i, p := range players {
				playerInfos[i] = network.PlayerInfo{ID: p.ID, Name: p.Name}
			}
			a.lobbyModel.SetPlayers(playerInfos)
		}
	})

	a.server.Start()

	// Wait for server to be ready
	time.Sleep(100 * time.Millisecond)

	if a.firebase != nil && a.firebaseConfigured && !a.localMode {
		// Online mode - publish to Firebase
		ip := a.getServerIP()
		err = a.firebase.CreateRoom(&signaling.Room{
			Code:       a.roomCode,
			MasterIP:   ip,
			MasterName: a.playerName,
			RoomName:   a.roomName,
			MaxPlayers: 8,
			Players:    1,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to publish room: %v\n", err)
		}
	}

	// Create lobby with master - show IP:port in local mode
	serverIP := ""
	if a.localMode {
		serverIP = a.getServerIP()
	}
	a.lobbyModel = NewLobbyModel(a.roomCode, a.roomName, serverIP, true, 8)
	a.lobbyModel.SetPlayers([]network.PlayerInfo{{ID: a.playerID, Name: a.playerName}})
	a.screen = ScreenLobby
}

func (a *App) joinRoomByCode(code string) {
	// Get room from Firebase
	room, err := a.firebase.GetRoom(code)
	if err != nil {
		a.joinModel.SetError("Room not found")
		return
	}

	// Connect to server
	client, err := network.NewClient(room.MasterIP, a.playerName)
	if err != nil {
		a.joinModel.SetError("Failed to connect: " + err.Error())
		return
	}

	a.client = client
	a.playerID = client.PlayerID()

	// Set up message handler for future updates
	a.client.OnMessage(func(msg *network.Message) {
		switch msg.Type {
		case network.MsgPlayerJoined:
			var payload network.PlayerJoinedPayload
			if err := json.Unmarshal(msg.Payload, &payload); err == nil {
				players := a.lobbyModel.players
				players = append(players, payload.Player)
				a.lobbyModel.SetPlayers(players)
			}
		case network.MsgPlayerLeft:
			var payload network.PlayerLeftPayload
			if err := json.Unmarshal(msg.Payload, &payload); err == nil {
				players := a.lobbyModel.players
				for i, p := range players {
					if p.ID == payload.PlayerID {
						players = append(players[:i], players[i+1:]...)
						break
					}
				}
				a.lobbyModel.SetPlayers(players)
			}
		case network.MsgGameStart:
			var payload network.GameStartPayload
			if err := json.Unmarshal(msg.Payload, &payload); err == nil {
				a.startMultiplayerGameFromServer(payload.Text)
			}
		}
	})

	a.client.Start()

	// Show lobby with initial player list from join response
	a.lobbyModel = NewLobbyModel(room.Code, room.RoomName, room.MasterIP, false, room.MaxPlayers)
	a.lobbyModel.SetPlayers(client.Players())
	a.screen = ScreenLobby
}

func (a *App) joinRoomByAddress(address string) {
	// Connect directly to server address
	client, err := network.NewClient(address, a.playerName)
	if err != nil {
		a.joinModel.SetError("Failed to connect: " + err.Error())
		return
	}

	a.client = client
	a.playerID = client.PlayerID()

	// Set up message handler for future updates
	a.client.OnMessage(func(msg *network.Message) {
		switch msg.Type {
		case network.MsgPlayerJoined:
			var payload network.PlayerJoinedPayload
			if err := json.Unmarshal(msg.Payload, &payload); err == nil {
				// Add new player to lobby
				players := a.lobbyModel.players
				players = append(players, payload.Player)
				a.lobbyModel.SetPlayers(players)
			}
		case network.MsgPlayerLeft:
			var payload network.PlayerLeftPayload
			if err := json.Unmarshal(msg.Payload, &payload); err == nil {
				// Remove player from lobby
				players := a.lobbyModel.players
				for i, p := range players {
					if p.ID == payload.PlayerID {
						players = append(players[:i], players[i+1:]...)
						break
					}
				}
				a.lobbyModel.SetPlayers(players)
			}
		case network.MsgGameStart:
			// Handle game start
			var payload network.GameStartPayload
			if err := json.Unmarshal(msg.Payload, &payload); err == nil {
				a.startMultiplayerGameFromServer(payload.Text)
			}
		}
	})

	a.client.Start()

	// For local mode, show address as room identifier with initial player list
	a.lobbyModel = NewLobbyModel(address, "Local Game", address, false, 8)
	a.lobbyModel.SetPlayers(client.Players())
	a.screen = ScreenLobby
}

func (a *App) leaveRoom() {
	a.cleanupMultiplayer()
}

func (a *App) startMultiplayerGame() {
	text := generateGameText()

	if a.server != nil {
		// Convert []*Player to []PlayerInfo
		players := a.server.GetPlayers()
		playerInfos := make([]network.PlayerInfo, len(players))
		for i, p := range players {
			playerInfos[i] = network.PlayerInfo{ID: p.ID, Name: p.Name}
		}

		// Master starts game
		a.multiplayerGame = NewMultiplayerGameModel(text, a.playerID, playerInfos)
		a.server.BroadcastAll(network.MsgGameStart, network.GameStartPayload{
			Text:      text,
			Countdown: 3,
		})
		a.screen = ScreenMultiplayerGame
	}
}

func (a *App) startMultiplayerGameFromServer(text string) {
	// Guest receives game start from server
	if a.client != nil {
		a.multiplayerGame = NewMultiplayerGameModel(text, a.playerID, a.client.Players())
		a.screen = ScreenMultiplayerGame
	}
}

func (a *App) finishMultiplayerGame() {
	a.screen = ScreenResults
	a.cleanupMultiplayer()
}

func (a *App) cleanupMultiplayer() {
	if a.server != nil {
		a.server.Close()
		a.server = nil
	}
	if a.client != nil {
		a.client.Close()
		a.client = nil
	}
}

func (a *App) getServerIP() string {
	addr := a.server.Addr().String()
	_, port, _ := net.SplitHostPort(addr)
	if a.localMode {
		// Local mode: show localhost
		return "localhost:" + port
	}
	if ip, err := network.GetPublicIP(); err == nil {
		return net.JoinHostPort(ip, port)
	}
	return addr
}

// View implements tea.Model
func (a *App) View() string {
	if a.quitting {
		return "Goodbye!\n"
	}

	var content string
	switch a.screen {
	case ScreenMenu:
		content = a.renderMenu()
	case ScreenSinglePlayer:
		if a.gameModel != nil {
			content = a.gameModel.View()
		}
	case ScreenResults:
		if a.resultsModel != nil {
			content = a.resultsModel.View()
		}
	case ScreenMultiplayerMenu:
		if a.multiplayerMenu != nil {
			content = a.multiplayerMenu.View()
		}
	case ScreenCreateRoom:
		content = "Creating room..."
	case ScreenJoinRoom:
		if a.joinModel != nil {
			content = a.joinModel.View()
		}
	case ScreenLobby:
		if a.lobbyModel != nil {
			content = a.lobbyModel.View()
		}
	case ScreenMultiplayerGame:
		if a.multiplayerGame != nil {
			content = a.multiplayerGame.View()
		}
	default:
		content = "Screen not implemented"
	}

	// Center the content
	return CenterLayout(a.width, a.height, content)
}

func (a *App) renderMenu() string {
	s := TitleStyle.Render("TYPING HERO") + "\n\n"

	for i, item := range a.menuItems {
		if i == a.menuCursor {
			s += SelectedItemStyle.Render("> "+item) + "\n"
		} else {
			s += MenuItemStyle.Render("  "+item) + "\n"
		}
	}

	s += "\n" + HelpStyle.Render("↑/↓: navigate • enter: select • q: quit")

	return s
}

func generateGameText() string {
	g := game.NewGame(20)
	return g.Target
}
