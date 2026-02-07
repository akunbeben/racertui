package tui

import (
	"github.com/akunbeben/racertui/internal/game"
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
	// Global quit
	if msg.String() == "ctrl+c" {
		a.quitting = true
		return a, tea.Quit
	}

	switch a.screen {
	case ScreenMenu:
		return a.handleMenuInput(msg)
	case ScreenSinglePlayer:
		return a.handleGameInput(msg)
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
		// Game aborted (e.g. Esc pressed)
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
		return "Multiplayer coming soon!\n\n" + HelpStyle.Render("Press q to quit")
	}
	return "Screen not implemented\n"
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
