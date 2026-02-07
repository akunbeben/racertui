package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type MultiplayerMenuModel struct {
	cursor int
	items  []string
}

func NewMultiplayerMenuModel() *MultiplayerMenuModel {
	return &MultiplayerMenuModel{
		items: []string{"Create Room", "Join Room", "Back"},
	}
}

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
			return -1, true
		}
		return m.cursor, false
	case "esc":
		return -1, true
	}
	return -1, false
}

func (m *MultiplayerMenuModel) View() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render("MULTIPLAYER") + "\n\n")
	for i, item := range m.items {
		if i == m.cursor {
			b.WriteString(SelectedItemStyle.Render("> "+item) + "\n")
		} else {
			b.WriteString(MenuItemStyle.Render("  "+item) + "\n")
		}
	}
	b.WriteString("\n" + HelpStyle.Render("↑/↓: navigate • enter: select • esc: back"))
	return b.String()
}
