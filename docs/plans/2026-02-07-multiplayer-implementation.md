# Multiplayer Typing Game Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Transform single-player Typing Hero into multiplayer racing game with room-based matchmaking via Firebase signaling.

**Architecture:** Room master acts as TCP game server, guests connect directly after discovering room via Firebase. All game state flows through master who broadcasts to all players.

**Tech Stack:** Go, Bubble Tea (TUI), Firebase Realtime Database, TCP sockets, JSON protocol

---

## Phase 1: Project Restructure & Foundation

### Task 1: Create Project Directory Structure

**Files:**
- Create: `cmd/racertui/main.go`
- Create: `internal/game/engine.go`
- Create: `internal/game/words.go`
- Create: `internal/tui/app.go`
- Modify: `main.go` (will be replaced)

**Step 1: Create directory structure**

```bash
mkdir -p cmd/racertui
mkdir -p internal/game
mkdir -p internal/network
mkdir -p internal/signaling
mkdir -p internal/storage
mkdir -p internal/tui
```

**Step 2: Create placeholder files**

Create `internal/game/words.go`:
```go
package game

// WordList contains words for typing practice
var WordList = []string{
	"go", "code", "game", "type", "fast",
	"hello", "world", "program", "learn", "fun",
	"keyboard", "screen", "terminal", "speed", "test",
	"practice", "skill", "master", "quick", "brown",
	"fox", "jump", "lazy", "dog", "the",
}
```

**Step 3: Verify build still works**

Run: `go build ./...`
Expected: No errors

**Step 4: Commit**

```bash
git add .
git commit -m "chore: create project directory structure"
```

---

### Task 2: Extract Game Engine

**Files:**
- Create: `internal/game/engine.go`
- Create: `internal/game/stats.go`

**Step 1: Create game engine**

Create `internal/game/engine.go`:
```go
package game

import (
	"math/rand"
	"strings"
	"time"
)

// GameState represents the current state of a typing game
type GameState struct {
	Target     string
	Typed      string
	Correct    int
	Incorrect  int
	StartTime  time.Time
	Started    bool
	Finished   bool
}

// NewGame creates a new game with random words
func NewGame(wordCount int) *GameState {
	words := pickRandomWords(wordCount)
	return &GameState{
		Target: strings.Join(words, " "),
	}
}

// ProcessInput handles a single character input
// Returns true if game is finished
func (g *GameState) ProcessInput(char byte) bool {
	if g.Finished {
		return true
	}

	// Start timer on first input
	if !g.Started {
		g.StartTime = time.Now()
		g.Started = true
	}

	g.Typed += string(char)

	// Track correctness
	pos := len(g.Typed) - 1
	if pos < len(g.Target) {
		if g.Typed[pos] == g.Target[pos] {
			g.Correct++
		} else {
			g.Incorrect++
		}
	}

	// Check win condition
	if len(g.Typed) >= len(g.Target) {
		g.Finished = true
		return true
	}

	return false
}

// Backspace removes the last character
func (g *GameState) Backspace() {
	if len(g.Typed) > 0 {
		g.Typed = g.Typed[:len(g.Typed)-1]
	}
}

// Progress returns completion percentage (0-100)
func (g *GameState) Progress() float64 {
	if len(g.Target) == 0 {
		return 0
	}
	return float64(len(g.Typed)) / float64(len(g.Target)) * 100
}

func pickRandomWords(count int) []string {
	rand.NewSource(time.Now().UnixNano())
	result := make([]string, count)
	for i := range result {
		result[i] = WordList[rand.Intn(len(WordList))]
	}
	return result
}
```

**Step 2: Create stats calculator**

Create `internal/game/stats.go`:
```go
package game

import "time"

// Stats contains game statistics
type Stats struct {
	Duration  time.Duration
	WPM       float64
	Accuracy  float64
	Correct   int
	Incorrect int
}

// CalculateStats computes final game statistics
func (g *GameState) CalculateStats() Stats {
	elapsed := time.Since(g.StartTime)

	var accuracy float64
	if g.Correct+g.Incorrect > 0 {
		accuracy = float64(g.Correct) / float64(g.Correct+g.Incorrect) * 100
	}

	var wpm float64
	minutes := elapsed.Minutes()
	if minutes > 0 {
		wpm = (float64(len(g.Typed)) / 5.0) / minutes
	}

	return Stats{
		Duration:  elapsed,
		WPM:       wpm,
		Accuracy:  accuracy,
		Correct:   g.Correct,
		Incorrect: g.Incorrect,
	}
}
```

**Step 3: Verify build**

Run: `go build ./...`
Expected: No errors

**Step 4: Commit**

```bash
git add internal/game/
git commit -m "feat: extract game engine to internal/game"
```

---

### Task 3: Setup Bubble Tea App Skeleton

**Files:**
- Modify: `go.mod` (add dependencies)
- Create: `internal/tui/app.go`
- Create: `internal/tui/styles.go`

**Step 1: Add Bubble Tea dependencies**

```bash
go get github.com/charmbracelet/bubbletea
go get github.com/charmbracelet/lipgloss
go get github.com/charmbracelet/bubbles
```

**Step 2: Create styles**

Create `internal/tui/styles.go`:
```go
package tui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	ColorPrimary   = lipgloss.Color("86")  // Cyan
	ColorSecondary = lipgloss.Color("241") // Gray
	ColorSuccess   = lipgloss.Color("82")  // Green
	ColorError     = lipgloss.Color("196") // Red
	ColorWarning   = lipgloss.Color("214") // Yellow

	// Styles
	TitleStyle = lipgloss.NewStyle().
			Foreground(ColorPrimary).
			Bold(true).
			Padding(1, 0)

	MenuItemStyle = lipgloss.NewStyle().
			PaddingLeft(2)

	SelectedItemStyle = lipgloss.NewStyle().
				Foreground(ColorPrimary).
				Bold(true).
				PaddingLeft(2)

	HelpStyle = lipgloss.NewStyle().
			Foreground(ColorSecondary).
			Italic(true)
)
```

**Step 3: Create app skeleton**

Create `internal/tui/app.go`:
```go
package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

// Screen represents different app screens
type Screen int

const (
	ScreenMenu Screen = iota
	ScreenSinglePlayer
	ScreenMultiplayerMenu
	ScreenCreateRoom
	ScreenJoinRoom
	ScreenLobby
	ScreenGame
	ScreenResults
)

// App is the main application model
type App struct {
	screen       Screen
	menuCursor   int
	menuItems    []string
	width        int
	height       int
	quitting     bool
}

// NewApp creates a new application
func NewApp() *App {
	return &App{
		screen:    ScreenMenu,
		menuItems: []string{"Single Player", "Multiplayer", "History", "Quit"},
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
	}
	return a, nil
}

func (a *App) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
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
		a.screen = ScreenSinglePlayer
	case 1: // Multiplayer
		a.screen = ScreenMultiplayerMenu
	case 2: // History
		// TODO: Show history
	case 3: // Quit
		a.quitting = true
		return a, tea.Quit
	}
	return a, nil
}

// View implements tea.Model
func (a *App) View() string {
	if a.quitting {
		return "Goodbye!\n"
	}

	switch a.screen {
	case ScreenMenu:
		return a.renderMenu()
	default:
		return "Screen not implemented\n"
	}
}

func (a *App) renderMenu() string {
	s := TitleStyle.Render("TYPING HERO") + "\n\n"

	for i, item := range a.menuItems {
		if i == a.menuCursor {
			s += SelectedItemStyle.Render("> " + item) + "\n"
		} else {
			s += MenuItemStyle.Render("  " + item) + "\n"
		}
	}

	s += "\n" + HelpStyle.Render("↑/↓: navigate • enter: select • q: quit")

	return s
}
```

**Step 4: Verify build**

Run: `go build ./...`
Expected: No errors

**Step 5: Commit**

```bash
git add go.mod go.sum internal/tui/
git commit -m "feat: add Bubble Tea app skeleton with main menu"
```

---

### Task 4: Create Entry Point

**Files:**
- Create: `cmd/racertui/main.go`
- Delete: `main.go` (old entry point)

**Step 1: Create new main.go**

Create `cmd/racertui/main.go`:
```go
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/akunbeben/racertui/internal/tui"
)

func main() {
	app := tui.NewApp()
	p := tea.NewProgram(app, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
```

**Step 2: Rename old main.go for reference**

```bash
mv main.go main.go.bak
```

**Step 3: Verify build and run**

Run: `go build ./cmd/racertui && ./racertui`
Expected: Shows menu with "TYPING HERO" title and options

**Step 4: Commit**

```bash
git add cmd/racertui/main.go
git rm main.go 2>/dev/null || true
git add main.go.bak
git commit -m "feat: create new entry point with Bubble Tea"
```

---

## Phase 2: Single Player with Bubble Tea

### Task 5: Implement Single Player Game Screen

**Files:**
- Create: `internal/tui/game.go`
- Modify: `internal/tui/app.go`

**Step 1: Create game view**

Create `internal/tui/game.go`:
```go
package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/akunbeben/racertui/internal/game"
)

// GameModel handles the typing game screen
type GameModel struct {
	game     *game.GameState
	finished bool
}

// NewGameModel creates a new single player game
func NewGameModel(wordCount int) *GameModel {
	return &GameModel{
		game: game.NewGame(wordCount),
	}
}

// Update handles input for the game
func (g *GameModel) Update(msg tea.KeyMsg) (finished bool, cmd tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return true, nil
	case "backspace":
		g.game.Backspace()
	default:
		// Only process printable characters
		if len(msg.String()) == 1 {
			char := msg.String()[0]
			if char >= 32 && char <= 126 {
				if g.game.ProcessInput(char) {
					g.finished = true
					return true, nil
				}
			}
		}
	}
	return false, nil
}

// View renders the game screen
func (g *GameModel) View() string {
	var b strings.Builder

	// Header
	header := lipgloss.NewStyle().
		Foreground(ColorPrimary).
		Bold(true).
		Render("TYPING HERO")
	b.WriteString(header + "\n\n")

	// Target text with coloring
	b.WriteString(g.renderTarget() + "\n\n")

	// Progress
	progress := fmt.Sprintf("Progress: %.0f%%", g.game.Progress())
	b.WriteString(HelpStyle.Render(progress) + "\n\n")

	// Help
	b.WriteString(HelpStyle.Render("Ctrl+C: quit"))

	return b.String()
}

func (g *GameModel) renderTarget() string {
	var b strings.Builder

	for i, ch := range g.game.Target {
		char := string(ch)
		if i < len(g.game.Typed) {
			if g.game.Typed[i] == byte(ch) {
				// Correct - green
				b.WriteString(lipgloss.NewStyle().Foreground(ColorSuccess).Render(char))
			} else {
				// Wrong - red
				b.WriteString(lipgloss.NewStyle().Foreground(ColorError).Render(char))
			}
		} else if i == len(g.game.Typed) {
			// Current position - highlight
			b.WriteString(lipgloss.NewStyle().
				Background(ColorWarning).
				Foreground(lipgloss.Color("0")).
				Render(char))
		} else {
			// Not yet typed - gray
			b.WriteString(lipgloss.NewStyle().Foreground(ColorSecondary).Render(char))
		}
	}

	return b.String()
}

// Stats returns game statistics
func (g *GameModel) Stats() game.Stats {
	return g.game.CalculateStats()
}

// IsFinished returns whether the game is complete
func (g *GameModel) IsFinished() bool {
	return g.finished
}
```

**Step 2: Verify build**

Run: `go build ./...`
Expected: No errors

**Step 3: Commit**

```bash
git add internal/tui/game.go
git commit -m "feat: implement single player game screen"
```

---

### Task 6: Implement Results Screen

**Files:**
- Create: `internal/tui/results.go`

**Step 1: Create results view**

Create `internal/tui/results.go`:
```go
package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/akunbeben/racertui/internal/game"
)

// ResultsModel displays game results
type ResultsModel struct {
	stats game.Stats
}

// NewResultsModel creates a results screen
func NewResultsModel(stats game.Stats) *ResultsModel {
	return &ResultsModel{stats: stats}
}

// View renders the results
func (r *ResultsModel) View() string {
	var b strings.Builder

	// Header
	header := lipgloss.NewStyle().
		Foreground(ColorPrimary).
		Bold(true).
		Render("GAME COMPLETE!")
	b.WriteString(header + "\n\n")

	// Stats box
	statsStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorPrimary).
		Padding(1, 2)

	stats := fmt.Sprintf(
		"Time:     %.1f seconds\n"+
			"WPM:      %.0f\n"+
			"Accuracy: %.1f%%\n\n"+
			"Correct:  %d characters\n"+
			"Errors:   %d characters",
		r.stats.Duration.Seconds(),
		r.stats.WPM,
		r.stats.Accuracy,
		r.stats.Correct,
		r.stats.Incorrect,
	)

	b.WriteString(statsStyle.Render(stats) + "\n\n")

	// Help
	b.WriteString(HelpStyle.Render("Press Enter to continue"))

	return b.String()
}
```

**Step 2: Verify build**

Run: `go build ./...`
Expected: No errors

**Step 3: Commit**

```bash
git add internal/tui/results.go
git commit -m "feat: implement results screen"
```

---

### Task 7: Integrate Game Flow in App

**Files:**
- Modify: `internal/tui/app.go`

**Step 1: Update App to handle game flow**

Replace `internal/tui/app.go` with full implementation:
```go
package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/akunbeben/racertui/internal/game"
)

// Screen represents different app screens
type Screen int

const (
	ScreenMenu Screen = iota
	ScreenSinglePlayer
	ScreenMultiplayerMenu
	ScreenCreateRoom
	ScreenJoinRoom
	ScreenLobby
	ScreenGame
	ScreenResults
)

// App is the main application model
type App struct {
	screen       Screen
	menuCursor   int
	menuItems    []string
	width        int
	height       int
	quitting     bool

	// Game state
	gameModel    *GameModel
	resultsModel *ResultsModel
	lastStats    game.Stats
}

// NewApp creates a new application
func NewApp() *App {
	return &App{
		screen:    ScreenMenu,
		menuItems: []string{"Single Player", "Multiplayer", "History", "Quit"},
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
	}
	return a, nil
}

func (a *App) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch a.screen {
	case ScreenMenu:
		return a.handleMenuInput(msg)
	case ScreenSinglePlayer:
		return a.handleGameInput(msg)
	case ScreenResults:
		return a.handleResultsInput(msg)
	default:
		if msg.String() == "ctrl+c" {
			a.quitting = true
			return a, tea.Quit
		}
	}
	return a, nil
}

func (a *App) handleMenuInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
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
		a.screen = ScreenMultiplayerMenu
	case 2: // History
		// TODO: Show history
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
	} else if finished {
		// Ctrl+C pressed, go back to menu
		a.screen = ScreenMenu
	}
	return a, cmd
}

func (a *App) handleResultsInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q", "enter":
		a.screen = ScreenMenu
	}
	return a, nil
}

// View implements tea.Model
func (a *App) View() string {
	if a.quitting {
		return "Goodbye!\n"
	}

	switch a.screen {
	case ScreenMenu:
		return a.renderMenu()
	case ScreenSinglePlayer:
		if a.gameModel != nil {
			return a.gameModel.View()
		}
	case ScreenResults:
		if a.resultsModel != nil {
			return a.resultsModel.View()
		}
	case ScreenMultiplayerMenu:
		return "Multiplayer coming soon!\n\n" + HelpStyle.Render("Press any key to go back")
	}
	return "Screen not implemented\n"
}

func (a *App) renderMenu() string {
	s := TitleStyle.Render("TYPING HERO") + "\n\n"

	for i, item := range a.menuItems {
		if i == a.menuCursor {
			s += SelectedItemStyle.Render("> " + item) + "\n"
		} else {
			s += MenuItemStyle.Render("  " + item) + "\n"
		}
	}

	s += "\n" + HelpStyle.Render("↑/↓: navigate • enter: select • q: quit")

	return s
}
```

**Step 2: Build and test manually**

Run: `go build ./cmd/racertui && ./racertui`
Expected: 
- Menu shows, can navigate
- "Single Player" starts game
- Typing works with colors
- Completing text shows results
- Enter returns to menu

**Step 3: Commit**

```bash
git add internal/tui/app.go
git commit -m "feat: integrate single player game flow"
```

---

### Task 8: Implement Local Storage

**Files:**
- Create: `internal/storage/models.go`
- Create: `internal/storage/history.go`

**Step 1: Create storage models**

Create `internal/storage/models.go`:
```go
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
```

**Step 2: Create history storage**

Create `internal/storage/history.go`:
```go
package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"github.com/akunbeben/racertui/internal/game"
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
		json.Unmarshal(data, &h.Results)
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
```

**Step 3: Add uuid dependency**

```bash
go get github.com/google/uuid
```

**Step 4: Verify build**

Run: `go build ./...`
Expected: No errors

**Step 5: Commit**

```bash
git add go.mod go.sum internal/storage/
git commit -m "feat: implement local JSON storage for game history"
```

---

### Task 9: Integrate Storage with App

**Files:**
- Modify: `internal/tui/app.go`
- Create: `internal/tui/history.go`

**Step 1: Create history view**

Create `internal/tui/history.go`:
```go
package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/akunbeben/racertui/internal/storage"
)

// HistoryModel displays game history
type HistoryModel struct {
	history *storage.History
	cursor  int
}

// NewHistoryModel creates a history screen
func NewHistoryModel(history *storage.History) *HistoryModel {
	return &HistoryModel{history: history}
}

// View renders the history
func (h *HistoryModel) View() string {
	var b strings.Builder

	header := lipgloss.NewStyle().
		Foreground(ColorPrimary).
		Bold(true).
		Render("GAME HISTORY")
	b.WriteString(header + "\n\n")

	results := h.history.GetRecent(10)
	if len(results) == 0 {
		b.WriteString(HelpStyle.Render("No games played yet") + "\n\n")
	} else {
		for i, r := range results {
			style := lipgloss.NewStyle()
			if i == h.cursor {
				style = style.Foreground(ColorPrimary).Bold(true)
			}

			mode := "SP"
			if r.Mode == "multiplayer" {
				mode = fmt.Sprintf("MP #%d", r.Position)
			}

			line := fmt.Sprintf("[%s] %.0f WPM  %.0f%% acc  %.1fs  %s",
				mode,
				r.WPM,
				r.Accuracy,
				r.DurationSec,
				r.PlayedAt.Format("Jan 2 15:04"),
			)
			b.WriteString(style.Render(line) + "\n")
		}
		b.WriteString("\n")
	}

	b.WriteString(HelpStyle.Render("Press any key to go back"))

	return b.String()
}
```

**Step 2: Update App to save and show history**

Add to `internal/tui/app.go` - add ScreenHistory, history field, and integrate:

In the App struct, add:
```go
	history      *storage.History
	historyModel *HistoryModel
```

Add ScreenHistory constant, update selectMenuItem for History, add handler.

**Step 3: Verify build and test**

Run: `go build ./cmd/racertui && ./racertui`
Expected: Play a game, check history shows the result

**Step 4: Commit**

```bash
git add internal/tui/
git commit -m "feat: integrate storage and add history screen"
```

---

## Phase 3: Networking

### Task 10: Define Network Protocol

**Files:**
- Create: `internal/network/protocol.go`
- Create: `internal/network/messages.go`

**Step 1: Create message types**

Create `internal/network/messages.go`:
```go
package network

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
	Type    MessageType `json:"type"`
	Payload interface{} `json:"payload"`
}

// JoinRoomPayload is sent when joining a room
type JoinRoomPayload struct {
	PlayerName string `json:"player_name"`
}

// RoomJoinedPayload confirms successful join
type RoomJoinedPayload struct {
	PlayerID string        `json:"player_id"`
	Players  []PlayerInfo  `json:"players"`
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
```

**Step 2: Create protocol encoder/decoder**

Create `internal/network/protocol.go`:
```go
package network

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
)

const maxMessageSize = 65536 // 64KB

// WriteMessage sends a length-prefixed JSON message
func WriteMessage(conn net.Conn, msg *Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal message: %w", err)
	}

	if len(data) > maxMessageSize {
		return fmt.Errorf("message too large: %d bytes", len(data))
	}

	// Write 4-byte length prefix (big endian)
	length := make([]byte, 4)
	binary.BigEndian.PutUint32(length, uint32(len(data)))

	if _, err := conn.Write(length); err != nil {
		return fmt.Errorf("write length: %w", err)
	}

	if _, err := conn.Write(data); err != nil {
		return fmt.Errorf("write data: %w", err)
	}

	return nil
}

// ReadMessage reads a length-prefixed JSON message
func ReadMessage(conn net.Conn) (*Message, error) {
	// Read 4-byte length prefix
	lengthBuf := make([]byte, 4)
	if _, err := io.ReadFull(conn, lengthBuf); err != nil {
		return nil, fmt.Errorf("read length: %w", err)
	}

	length := binary.BigEndian.Uint32(lengthBuf)
	if length > maxMessageSize {
		return nil, fmt.Errorf("message too large: %d bytes", length)
	}

	// Read message data
	data := make([]byte, length)
	if _, err := io.ReadFull(conn, data); err != nil {
		return nil, fmt.Errorf("read data: %w", err)
	}

	var msg Message
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, fmt.Errorf("unmarshal message: %w", err)
	}

	return &msg, nil
}

// Send is a helper to send typed messages
func Send(conn net.Conn, msgType MessageType, payload interface{}) error {
	return WriteMessage(conn, &Message{
		Type:    msgType,
		Payload: payload,
	})
}
```

**Step 3: Verify build**

Run: `go build ./...`
Expected: No errors

**Step 4: Commit**

```bash
git add internal/network/
git commit -m "feat: define network protocol and message types"
```

---

### Task 11: Implement TCP Server (Room Master)

**Files:**
- Create: `internal/network/server.go`

**Step 1: Create TCP server**

Create `internal/network/server.go`:
```go
package network

import (
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Server is a TCP game server (room master)
type Server struct {
	listener    net.Listener
	players     map[string]*Player
	playersMu   sync.RWMutex
	roomCode    string
	roomName    string
	maxPlayers  int
	onMessage   func(playerID string, msg *Message)
	onConnect   func(player *Player)
	onDisconnect func(playerID string)
	closed      bool
}

// Player represents a connected player
type Player struct {
	ID       string
	Name     string
	Conn     net.Conn
	Progress PlayerProgressPayload
}

// ServerConfig configures the server
type ServerConfig struct {
	RoomCode   string
	RoomName   string
	MaxPlayers int
	Port       int
}

// NewServer creates a new game server
func NewServer(cfg ServerConfig) (*Server, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Port))
	if err != nil {
		return nil, fmt.Errorf("listen: %w", err)
	}

	return &Server{
		listener:   listener,
		players:    make(map[string]*Player),
		roomCode:   cfg.RoomCode,
		roomName:   cfg.RoomName,
		maxPlayers: cfg.MaxPlayers,
	}, nil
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

	// Parse payload
	payload, ok := msg.Payload.(map[string]interface{})
	if !ok {
		return
	}
	playerName, _ := payload["player_name"].(string)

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
	s.playersMu.Unlock()

	// Send room joined
	Send(conn, MsgRoomJoined, RoomJoinedPayload{
		PlayerID: player.ID,
		Players:  s.getPlayerList(),
	})

	// Broadcast player joined
	s.Broadcast(MsgPlayerJoined, PlayerJoinedPayload{
		Player: PlayerInfo{ID: player.ID, Name: player.Name},
	}, player.ID)

	if s.onConnect != nil {
		s.onConnect(player)
	}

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

	s.Broadcast(MsgPlayerLeft, PlayerLeftPayload{PlayerID: player.ID}, "")

	if s.onDisconnect != nil {
		s.onDisconnect(player.ID)
	}
}

// Broadcast sends a message to all players except excludeID
func (s *Server) Broadcast(msgType MessageType, payload interface{}, excludeID string) {
	s.playersMu.RLock()
	defer s.playersMu.RUnlock()

	for id, player := range s.players {
		if id != excludeID {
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
		result = append(result, PlayerInfo{ID: p.ID, Name: p.Name})
	}
	return result
}

// Close shuts down the server
func (s *Server) Close() error {
	s.closed = true
	return s.listener.Close()
}
```

**Step 2: Verify build**

Run: `go build ./...`
Expected: No errors

**Step 3: Commit**

```bash
git add internal/network/server.go
git commit -m "feat: implement TCP server for room master"
```

---

### Task 12: Implement TCP Client (Guest)

**Files:**
- Create: `internal/network/client.go`

**Step 1: Create TCP client**

Create `internal/network/client.go`:
```go
package network

import (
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
		if payload, ok := msg.Payload.(map[string]interface{}); ok {
			return nil, fmt.Errorf("server error: %v", payload["message"])
		}
		return nil, fmt.Errorf("server error")
	}

	if msg.Type != MsgRoomJoined {
		conn.Close()
		return nil, fmt.Errorf("unexpected response: %s", msg.Type)
	}

	// Parse response
	if payload, ok := msg.Payload.(map[string]interface{}); ok {
		c.playerID, _ = payload["player_id"].(string)
		if players, ok := payload["players"].([]interface{}); ok {
			for _, p := range players {
				if pm, ok := p.(map[string]interface{}); ok {
					c.players = append(c.players, PlayerInfo{
						ID:   pm["id"].(string),
						Name: pm["name"].(string),
					})
				}
			}
		}
	}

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
			// Connection lost
			if c.onMessage != nil {
				c.onMessage(&Message{Type: MsgError, Payload: ErrorPayload{
					Code:    "connection_lost",
					Message: "connection to server lost",
				}})
			}
			return
		}

		// Handle player list updates
		c.mu.Lock()
		switch msg.Type {
		case MsgPlayerJoined:
			if payload, ok := msg.Payload.(map[string]interface{}); ok {
				if player, ok := payload["player"].(map[string]interface{}); ok {
					c.players = append(c.players, PlayerInfo{
						ID:   player["id"].(string),
						Name: player["name"].(string),
					})
				}
			}
		case MsgPlayerLeft:
			if payload, ok := msg.Payload.(map[string]interface{}); ok {
				leftID, _ := payload["player_id"].(string)
				for i, p := range c.players {
					if p.ID == leftID {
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
```

**Step 2: Verify build**

Run: `go build ./...`
Expected: No errors

**Step 3: Commit**

```bash
git add internal/network/client.go
git commit -m "feat: implement TCP client for guests"
```

---

### Task 13: Implement Firebase Signaling

**Files:**
- Create: `internal/signaling/firebase.go`
- Create: `internal/signaling/room.go`

**Step 1: Create room code generator**

Create `internal/signaling/room.go`:
```go
package signaling

import (
	"math/rand"
	"strings"
	"time"
)

const (
	codeLength = 6
	codeChars  = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // no I,O,0,1 to avoid confusion
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

// GenerateRoomCode creates a random room code
func GenerateRoomCode() string {
	var b strings.Builder
	for i := 0; i < codeLength; i++ {
		b.WriteByte(codeChars[rand.Intn(len(codeChars))])
	}
	return b.String()
}

// Room represents a room in the signaling server
type Room struct {
	Code       string `json:"code"`
	MasterIP   string `json:"master_ip"`
	MasterName string `json:"master_name"`
	RoomName   string `json:"room_name"`
	Players    int    `json:"players"`
	MaxPlayers int    `json:"max_players"`
	CreatedAt  int64  `json:"created_at"`
}
```

**Step 2: Create Firebase client**

Create `internal/signaling/firebase.go`:
```go
package signaling

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Firebase is a minimal Firebase Realtime Database client
type Firebase struct {
	baseURL string
	client  *http.Client
}

// NewFirebase creates a new Firebase client
// databaseURL should be like "https://your-project.firebaseio.com"
func NewFirebase(databaseURL string) *Firebase {
	return &Firebase{
		baseURL: databaseURL,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

// CreateRoom publishes a room to Firebase
func (f *Firebase) CreateRoom(room *Room) error {
	room.CreatedAt = time.Now().Unix()

	data, err := json.Marshal(room)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("%s/rooms/%s.json", f.baseURL, room.Code)
	req, err := http.NewRequest("PUT", url, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := f.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("firebase error: %s", body)
	}

	return nil
}

// GetRoom fetches a room by code
func (f *Firebase) GetRoom(code string) (*Room, error) {
	url := fmt.Sprintf("%s/rooms/%s.json", f.baseURL, code)
	resp, err := f.client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("room not found")
	}

	var room Room
	if err := json.NewDecoder(resp.Body).Decode(&room); err != nil {
		return nil, err
	}

	if room.Code == "" {
		return nil, fmt.Errorf("room not found")
	}

	return &room, nil
}

// UpdatePlayerCount updates the player count for a room
func (f *Firebase) UpdatePlayerCount(code string, count int) error {
	data, _ := json.Marshal(map[string]int{"players": count})
	url := fmt.Sprintf("%s/rooms/%s.json", f.baseURL, code)
	req, err := http.NewRequest("PATCH", url, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := f.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}

// DeleteRoom removes a room
func (f *Firebase) DeleteRoom(code string) error {
	url := fmt.Sprintf("%s/rooms/%s.json", f.baseURL, code)
	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return err
	}

	resp, err := f.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}

// ListRooms returns all available rooms
func (f *Firebase) ListRooms() ([]Room, error) {
	url := fmt.Sprintf("%s/rooms.json", f.baseURL)
	resp, err := f.client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var roomMap map[string]Room
	if err := json.NewDecoder(resp.Body).Decode(&roomMap); err != nil {
		return nil, err
	}

	rooms := make([]Room, 0, len(roomMap))
	now := time.Now().Unix()
	for _, room := range roomMap {
		// Skip expired rooms (older than 1 hour)
		if now-room.CreatedAt < 3600 {
			rooms = append(rooms, room)
		}
	}

	return rooms, nil
}
```

**Step 3: Verify build**

Run: `go build ./...`
Expected: No errors

**Step 4: Commit**

```bash
git add internal/signaling/
git commit -m "feat: implement Firebase signaling for room discovery"
```

---

## Phase 4: Multiplayer Game Flow

### Task 14: Create Multiplayer Menu

**Files:**
- Create: `internal/tui/multiplayer_menu.go`

**Step 1: Create multiplayer menu**

Create `internal/tui/multiplayer_menu.go`:
```go
package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// MultiplayerMenuModel handles multiplayer menu
type MultiplayerMenuModel struct {
	cursor int
	items  []string
}

// NewMultiplayerMenuModel creates multiplayer menu
func NewMultiplayerMenuModel() *MultiplayerMenuModel {
	return &MultiplayerMenuModel{
		items: []string{"Create Room", "Join Room", "Back"},
	}
}

// Update handles input
func (m *MultiplayerMenuModel) Update(msg tea.KeyMsg) (selected int, back bool) {
	switch msg.String() {
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.items)-1 {
			m.cursor++
		}
	case "enter":
		if m.cursor == len(m.items)-1 {
			return -1, true // Back
		}
		return m.cursor, false
	case "esc":
		return -1, true
	}
	return -1, false
}

// View renders the menu
func (m *MultiplayerMenuModel) View() string {
	var b strings.Builder

	b.WriteString(TitleStyle.Render("MULTIPLAYER") + "\n\n")

	for i, item := range m.items {
		if i == m.cursor {
			b.WriteString(SelectedItemStyle.Render("> " + item) + "\n")
		} else {
			b.WriteString(MenuItemStyle.Render("  " + item) + "\n")
		}
	}

	b.WriteString("\n" + HelpStyle.Render("↑/↓: navigate • enter: select • esc: back"))

	return b.String()
}
```

**Step 2: Verify build**

Run: `go build ./...`
Expected: No errors

**Step 3: Commit**

```bash
git add internal/tui/multiplayer_menu.go
git commit -m "feat: add multiplayer menu"
```

---

### Task 15: Create Lobby Screen

**Files:**
- Create: `internal/tui/lobby.go`

**Step 1: Create lobby view**

Create `internal/tui/lobby.go`:
```go
package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/akunbeben/racertui/internal/network"
)

// LobbyModel handles the room lobby
type LobbyModel struct {
	roomCode   string
	roomName   string
	isMaster   bool
	players    []network.PlayerInfo
	maxPlayers int
	canStart   bool
}

// NewLobbyModel creates a lobby screen
func NewLobbyModel(roomCode, roomName string, isMaster bool, maxPlayers int) *LobbyModel {
	return &LobbyModel{
		roomCode:   roomCode,
		roomName:   roomName,
		isMaster:   isMaster,
		maxPlayers: maxPlayers,
	}
}

// SetPlayers updates the player list
func (l *LobbyModel) SetPlayers(players []network.PlayerInfo) {
	l.players = players
	l.canStart = len(players) >= 2
}

// Update handles input
func (l *LobbyModel) Update(msg tea.KeyMsg) (startGame bool, leave bool) {
	switch msg.String() {
	case "enter", "s":
		if l.isMaster && l.canStart {
			return true, false
		}
	case "esc", "q":
		return false, true
	}
	return false, false
}

// View renders the lobby
func (l *LobbyModel) View() string {
	var b strings.Builder

	// Header with room code
	b.WriteString(TitleStyle.Render("LOBBY") + "\n")

	codeStyle := lipgloss.NewStyle().
		Background(ColorPrimary).
		Foreground(lipgloss.Color("0")).
		Bold(true).
		Padding(0, 1)
	b.WriteString("Room Code: " + codeStyle.Render(l.roomCode) + "\n")
	b.WriteString(HelpStyle.Render(l.roomName) + "\n\n")

	// Player list
	b.WriteString(fmt.Sprintf("Players (%d/%d):\n", len(l.players), l.maxPlayers))
	for i, p := range l.players {
		prefix := "  "
		if i == 0 {
			prefix = "* " // Master
		}
		b.WriteString(prefix + p.Name + "\n")
	}
	b.WriteString("\n")

	// Actions
	if l.isMaster {
		if l.canStart {
			b.WriteString(SelectedItemStyle.Render("[S] Start Game") + "\n")
		} else {
			b.WriteString(HelpStyle.Render("Waiting for players...") + "\n")
		}
	} else {
		b.WriteString(HelpStyle.Render("Waiting for host to start...") + "\n")
	}

	b.WriteString("\n" + HelpStyle.Render("esc: leave room"))

	return b.String()
}
```

**Step 2: Verify build**

Run: `go build ./...`
Expected: No errors

**Step 3: Commit**

```bash
git add internal/tui/lobby.go
git commit -m "feat: add lobby screen for multiplayer"
```

---

### Task 16: Create Join Room Screen

**Files:**
- Create: `internal/tui/join.go`

**Step 1: Create join screen**

Create `internal/tui/join.go`:
```go
package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/textinput"
)

// JoinRoomModel handles room code input
type JoinRoomModel struct {
	codeInput textinput.Model
	nameInput textinput.Model
	focused   int // 0 = code, 1 = name
	err       string
}

// NewJoinRoomModel creates a join room screen
func NewJoinRoomModel() *JoinRoomModel {
	code := textinput.New()
	code.Placeholder = "ABC123"
	code.CharLimit = 6
	code.Width = 10
	code.Focus()

	name := textinput.New()
	name.Placeholder = "Your Name"
	name.CharLimit = 20
	name.Width = 20

	return &JoinRoomModel{
		codeInput: code,
		nameInput: name,
	}
}

// Update handles input
func (j *JoinRoomModel) Update(msg tea.KeyMsg) (code, name string, cancel bool, cmd tea.Cmd) {
	switch msg.String() {
	case "tab", "down":
		if j.focused == 0 {
			j.focused = 1
			j.codeInput.Blur()
			j.nameInput.Focus()
		}
		return "", "", false, nil
	case "shift+tab", "up":
		if j.focused == 1 {
			j.focused = 0
			j.nameInput.Blur()
			j.codeInput.Focus()
		}
		return "", "", false, nil
	case "enter":
		code := strings.ToUpper(strings.TrimSpace(j.codeInput.Value()))
		name := strings.TrimSpace(j.nameInput.Value())
		if len(code) == 6 && len(name) > 0 {
			return code, name, false, nil
		}
		if len(code) != 6 {
			j.err = "Room code must be 6 characters"
		} else if len(name) == 0 {
			j.err = "Please enter your name"
		}
		return "", "", false, nil
	case "esc":
		return "", "", true, nil
	}

	// Update focused input
	var inputCmd tea.Cmd
	if j.focused == 0 {
		j.codeInput, inputCmd = j.codeInput.Update(msg)
	} else {
		j.nameInput, inputCmd = j.nameInput.Update(msg)
	}

	return "", "", false, inputCmd
}

// SetError displays an error message
func (j *JoinRoomModel) SetError(err string) {
	j.err = err
}

// View renders the join screen
func (j *JoinRoomModel) View() string {
	var b strings.Builder

	b.WriteString(TitleStyle.Render("JOIN ROOM") + "\n\n")

	b.WriteString("Room Code:\n")
	b.WriteString(j.codeInput.View() + "\n\n")

	b.WriteString("Your Name:\n")
	b.WriteString(j.nameInput.View() + "\n\n")

	if j.err != "" {
		errStyle := lipgloss.NewStyle().Foreground(ColorError)
		b.WriteString(errStyle.Render(j.err) + "\n\n")
	}

	b.WriteString(HelpStyle.Render("tab: next field • enter: join • esc: back"))

	return b.String()
}

// Init initializes the text inputs
func (j *JoinRoomModel) Init() tea.Cmd {
	return textinput.Blink
}
```

**Step 2: Verify build**

Run: `go build ./...`
Expected: No errors

**Step 3: Commit**

```bash
git add internal/tui/join.go
git commit -m "feat: add join room screen with text input"
```

---

### Task 17: Create Multiplayer Game Screen

**Files:**
- Create: `internal/tui/multiplayer_game.go`

**Step 1: Create multiplayer game view**

Create `internal/tui/multiplayer_game.go`:
```go
package tui

import (
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/akunbeben/racertui/internal/game"
	"github.com/akunbeben/racertui/internal/network"
)

// MultiplayerGameModel handles multiplayer racing
type MultiplayerGameModel struct {
	game       *game.GameState
	playerID   string
	players    map[string]*PlayerState
	finished   bool
	targetLen  int
}

// PlayerState tracks a player's progress
type PlayerState struct {
	ID       string
	Name     string
	Progress float64
	WPM      float64
	Finished bool
	Position int
}

// NewMultiplayerGameModel creates a multiplayer game
func NewMultiplayerGameModel(text string, playerID string, players []network.PlayerInfo) *MultiplayerGameModel {
	m := &MultiplayerGameModel{
		game:      &game.GameState{Target: text},
		playerID:  playerID,
		players:   make(map[string]*PlayerState),
		targetLen: len(text),
	}

	for _, p := range players {
		m.players[p.ID] = &PlayerState{
			ID:   p.ID,
			Name: p.Name,
		}
	}

	return m
}

// Update handles input
func (m *MultiplayerGameModel) Update(msg tea.KeyMsg) (finished bool, progress network.PlayerProgressPayload) {
	switch msg.String() {
	case "backspace":
		m.game.Backspace()
	default:
		if len(msg.String()) == 1 {
			char := msg.String()[0]
			if char >= 32 && char <= 126 {
				if m.game.ProcessInput(char) {
					m.finished = true
				}
			}
		}
	}

	// Return current progress
	return m.finished, network.PlayerProgressPayload{
		PlayerID:  m.playerID,
		Position:  len(m.game.Typed),
		Correct:   m.game.Correct,
		Incorrect: m.game.Incorrect,
		WPM:       m.calculateWPM(),
	}
}

// UpdatePlayerState updates a remote player's state
func (m *MultiplayerGameModel) UpdatePlayerState(p network.PlayerProgressPayload) {
	if state, ok := m.players[p.PlayerID]; ok {
		state.Progress = float64(p.Position) / float64(m.targetLen) * 100
		state.WPM = p.WPM
	}
}

// SetPlayerFinished marks a player as finished
func (m *MultiplayerGameModel) SetPlayerFinished(playerID string, position int) {
	if state, ok := m.players[playerID]; ok {
		state.Finished = true
		state.Position = position
		state.Progress = 100
	}
}

func (m *MultiplayerGameModel) calculateWPM() float64 {
	stats := m.game.CalculateStats()
	return stats.WPM
}

// Stats returns game statistics
func (m *MultiplayerGameModel) Stats() game.Stats {
	return m.game.CalculateStats()
}

// View renders the multiplayer game
func (m *MultiplayerGameModel) View() string {
	var b strings.Builder

	// Header
	b.WriteString(TitleStyle.Render("TYPING RACE") + "\n\n")

	// Target text
	b.WriteString(m.renderTarget() + "\n\n")

	// Player progress bars
	b.WriteString("Players:\n")
	
	// Sort players by progress
	sorted := m.getSortedPlayers()
	for _, p := range sorted {
		b.WriteString(m.renderPlayerBar(p) + "\n")
	}

	b.WriteString("\n" + HelpStyle.Render("Type to race!"))

	return b.String()
}

func (m *MultiplayerGameModel) renderTarget() string {
	var b strings.Builder

	for i, ch := range m.game.Target {
		char := string(ch)
		if i < len(m.game.Typed) {
			if m.game.Typed[i] == byte(ch) {
				b.WriteString(lipgloss.NewStyle().Foreground(ColorSuccess).Render(char))
			} else {
				b.WriteString(lipgloss.NewStyle().Foreground(ColorError).Render(char))
			}
		} else if i == len(m.game.Typed) {
			b.WriteString(lipgloss.NewStyle().
				Background(ColorWarning).
				Foreground(lipgloss.Color("0")).
				Render(char))
		} else {
			b.WriteString(lipgloss.NewStyle().Foreground(ColorSecondary).Render(char))
		}
	}

	return b.String()
}

func (m *MultiplayerGameModel) renderPlayerBar(p *PlayerState) string {
	barWidth := 30
	filled := int(p.Progress / 100 * float64(barWidth))
	if filled > barWidth {
		filled = barWidth
	}

	bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)

	name := p.Name
	if p.ID == m.playerID {
		name = "You"
	}
	if len(name) > 10 {
		name = name[:10]
	}

	status := fmt.Sprintf("%.0f WPM", p.WPM)
	if p.Finished {
		status = fmt.Sprintf("#%d", p.Position)
	}

	style := lipgloss.NewStyle()
	if p.ID == m.playerID {
		style = style.Foreground(ColorPrimary).Bold(true)
	}

	return style.Render(fmt.Sprintf("%-10s %s %.0f%% %s", name, bar, p.Progress, status))
}

func (m *MultiplayerGameModel) getSortedPlayers() []*PlayerState {
	result := make([]*PlayerState, 0, len(m.players))
	for _, p := range m.players {
		result = append(result, p)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Progress > result[j].Progress
	})
	return result
}
```

**Step 2: Verify build**

Run: `go build ./...`
Expected: No errors

**Step 3: Commit**

```bash
git add internal/tui/multiplayer_game.go
git commit -m "feat: add multiplayer game screen with progress bars"
```

---

### Task 18: Integrate All Multiplayer Components

**Files:**
- Modify: `internal/tui/app.go` (major update)

This is a larger task that integrates:
- Multiplayer menu
- Create room flow (server + Firebase)
- Join room flow (client + Firebase)
- Lobby with player list
- Game with real-time sync
- Results

**Step 1: Update app.go with full multiplayer support**

This requires a significant rewrite to add all the multiplayer state and transitions. The file will grow to ~400 lines.

Key additions:
- Firebase URL configuration
- Server/client instances
- Message handling goroutines
- Screen transitions for multiplayer flow

**Step 2: Verify build and test**

Run: `go build ./cmd/racertui`

**Step 3: Manual testing**
- Create room (need Firebase URL configured)
- Join room from another terminal
- Test game sync

**Step 4: Commit**

```bash
git add internal/tui/app.go
git commit -m "feat: integrate full multiplayer game flow"
```

---

## Phase 5: Polish & Configuration

### Task 19: Add Configuration

**Files:**
- Create: `internal/config/config.go`

**Step 1: Create config loader**

Create `internal/config/config.go`:
```go
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config holds application configuration
type Config struct {
	PlayerName  string `json:"player_name"`
	FirebaseURL string `json:"firebase_url"`
	WordCount   int    `json:"word_count"`
	MaxPlayers  int    `json:"max_players"`
}

// DefaultConfig returns sensible defaults
func DefaultConfig() *Config {
	return &Config{
		PlayerName:  "",
		FirebaseURL: "", // Must be set by user
		WordCount:   20,
		MaxPlayers:  8,
	}
}

// Load reads config from ~/.racertui/config.json
func Load() (*Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return DefaultConfig(), nil
	}

	path := filepath.Join(home, ".racertui", "config.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return DefaultConfig(), nil
	}

	cfg := DefaultConfig()
	if err := json.Unmarshal(data, cfg); err != nil {
		return DefaultConfig(), nil
	}

	return cfg, nil
}

// Save writes config to ~/.racertui/config.json
func (c *Config) Save() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	dir := filepath.Join(home, ".racertui")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(dir, "config.json"), data, 0644)
}
```

**Step 2: Verify build**

Run: `go build ./...`

**Step 3: Commit**

```bash
git add internal/config/
git commit -m "feat: add configuration file support"
```

---

### Task 20: Add Public IP Detection

**Files:**
- Create: `internal/network/ip.go`

**Step 1: Create IP detection**

Create `internal/network/ip.go`:
```go
package network

import (
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// GetPublicIP returns the public IP address
func GetPublicIP() (string, error) {
	client := &http.Client{Timeout: 5 * time.Second}

	// Try multiple services
	services := []string{
		"https://api.ipify.org",
		"https://ifconfig.me/ip",
		"https://icanhazip.com",
	}

	for _, url := range services {
		resp, err := client.Get(url)
		if err != nil {
			continue
		}
		defer resp.Body.Close()

		ip, err := io.ReadAll(resp.Body)
		if err != nil {
			continue
		}

		return strings.TrimSpace(string(ip)), nil
	}

	// Fallback to local IP
	return GetLocalIP()
}

// GetLocalIP returns the local network IP
func GetLocalIP() (string, error) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "", err
	}

	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String(), nil
			}
		}
	}

	return "127.0.0.1", nil
}
```

**Step 2: Verify build**

Run: `go build ./...`

**Step 3: Commit**

```bash
git add internal/network/ip.go
git commit -m "feat: add public IP detection for room hosting"
```

---

### Task 21: Delete Old Main & Cleanup

**Files:**
- Delete: `main.go.bak`
- Update: `.gitignore`

**Step 1: Remove backup file**

```bash
rm -f main.go.bak
```

**Step 2: Update .gitignore**

Add to `.gitignore`:
```
# Build output
/racertui
*.exe

# IDE
.idea/
.vscode/
*.swp

# OS
.DS_Store

# Worktrees
.worktrees/
```

**Step 3: Commit**

```bash
git add .gitignore
git rm main.go.bak 2>/dev/null || true
git commit -m "chore: cleanup old files and update gitignore"
```

---

### Task 22: Final Integration Test

**Step 1: Build final binary**

```bash
go build -o racertui ./cmd/racertui
```

**Step 2: Test single player**

```bash
./racertui
# Select Single Player, complete a game, check history
```

**Step 3: Test multiplayer (requires Firebase)**

1. Configure Firebase URL in `~/.racertui/config.json`
2. Run `./racertui` → Multiplayer → Create Room
3. In another terminal: `./racertui` → Multiplayer → Join Room
4. Enter room code, play race

**Step 4: Commit any fixes**

```bash
git add -A
git commit -m "fix: integration test fixes"
```

---

## Summary

| Phase | Tasks | Description |
|-------|-------|-------------|
| 1 | 1-4 | Project restructure, game engine, Bubble Tea skeleton |
| 2 | 5-9 | Single player migration, storage, history |
| 3 | 10-13 | TCP server/client, Firebase signaling |
| 4 | 14-18 | Multiplayer UI screens and game flow |
| 5 | 19-22 | Configuration, IP detection, cleanup |

**Total estimated time:** 4-6 hours for experienced Go developer

**Key dependencies:**
- `github.com/charmbracelet/bubbletea`
- `github.com/charmbracelet/lipgloss`
- `github.com/charmbracelet/bubbles`
- `github.com/google/uuid`

**External requirement:**
- Firebase Realtime Database (free tier sufficient)
