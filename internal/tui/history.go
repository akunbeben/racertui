package tui

import (
	"fmt"
	"strings"

	"github.com/akunbeben/racertui/internal/storage"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type HistoryModel struct {
	history *storage.History
	cursor  int
}

func NewHistoryModel(history *storage.History) *HistoryModel {
	return &HistoryModel{history: history}
}

func (h *HistoryModel) Update(msg tea.KeyMsg) (quit bool) {
	results := h.history.GetRecent(10)
	maxIndex := len(results) - 1
	if maxIndex < 0 {
		maxIndex = 0
	}

	switch msg.String() {
	case "up", "k":
		if h.cursor > 0 {
			h.cursor--
		}
	case "down", "j":
		if h.cursor < maxIndex {
			h.cursor++
		}
	case "enter", "q", "esc":
		return true
	}
	return false
}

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

	b.WriteString(HelpStyle.Render("↑/↓: navigate • enter/q: back"))

	return b.String()
}
