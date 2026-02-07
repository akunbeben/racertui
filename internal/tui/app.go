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
	screen     Screen
	menuCursor int
	menuItems  []string
	width      int
	height     int
	quitting   bool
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
			s += SelectedItemStyle.Render("> "+item) + "\n"
		} else {
			s += MenuItemStyle.Render("  "+item) + "\n"
		}
	}

	s += "\n" + HelpStyle.Render("↑/↓: navigate • enter: select • q: quit")

	return s
}
