package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/akunbeben/racertui/internal/game"
	"github.com/akunbeben/racertui/internal/network"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type MultiplayerGameModel struct {
	game      *game.GameState
	playerID  string
	players   map[string]*PlayerState
	finished  bool
	targetLen int
}

type PlayerState struct {
	ID       string
	Name     string
	Progress float64
	WPM      float64
	Finished bool
	Position int
}

func NewMultiplayerGameModel(text string, playerID string, players []network.PlayerInfo) *MultiplayerGameModel {
	m := &MultiplayerGameModel{
		game:      &game.GameState{Target: text},
		playerID:  playerID,
		players:   make(map[string]*PlayerState),
		targetLen: len(text),
	}
	for _, p := range players {
		m.players[p.ID] = &PlayerState{ID: p.ID, Name: p.Name}
	}
	return m
}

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
	return m.finished, network.PlayerProgressPayload{
		PlayerID:  m.playerID,
		Position:  len(m.game.Typed),
		Correct:   m.game.Correct,
		Incorrect: m.game.Incorrect,
		WPM:       m.game.CalculateStats().WPM,
	}
}

func (m *MultiplayerGameModel) UpdatePlayerState(p network.PlayerProgressPayload) {
	if state, ok := m.players[p.PlayerID]; ok {
		state.Progress = float64(p.Position) / float64(m.targetLen) * 100
		state.WPM = p.WPM
	}
}

func (m *MultiplayerGameModel) SetPlayerFinished(playerID string, position int) {
	if state, ok := m.players[playerID]; ok {
		state.Finished = true
		state.Position = position
		state.Progress = 100
	}
}

func (m *MultiplayerGameModel) View() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render("TYPING RACE") + "\n\n")
	b.WriteString(m.renderTarget() + "\n\n")
	b.WriteString("Players:\n")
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
