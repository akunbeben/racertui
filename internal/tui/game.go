package tui

import (
	"fmt"
	"strings"

	"github.com/akunbeben/racertui/internal/game"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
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
	case "esc":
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
