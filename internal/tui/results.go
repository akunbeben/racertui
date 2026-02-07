package tui

import (
	"fmt"
	"strings"

	"github.com/akunbeben/racertui/internal/game"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ResultsModel displays game results
type ResultsModel struct {
	stats game.Stats
}

// NewResultsModel creates a results screen
func NewResultsModel(stats game.Stats) *ResultsModel {
	return &ResultsModel{stats: stats}
}

// Update handles input for the results screen
func (r *ResultsModel) Update(msg tea.KeyMsg) (quit bool) {
	switch msg.String() {
	case "enter", "q", "esc":
		return true
	}
	return false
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
