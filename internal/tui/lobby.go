package tui

import (
	"fmt"
	"strings"

	"github.com/akunbeben/racertui/internal/network"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type LobbyModel struct {
	roomCode   string
	roomName   string
	serverIP   string
	isMaster   bool
	players    []network.PlayerInfo
	maxPlayers int
	canStart   bool
}

func NewLobbyModel(roomCode, roomName, serverIP string, isMaster bool, maxPlayers int) *LobbyModel {
	return &LobbyModel{
		roomCode:   roomCode,
		roomName:   roomName,
		serverIP:   serverIP,
		isMaster:   isMaster,
		maxPlayers: maxPlayers,
	}
}

func (l *LobbyModel) SetPlayers(players []network.PlayerInfo) {
	l.players = players
	l.canStart = len(players) >= 2
}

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

func (l *LobbyModel) View() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render("LOBBY") + "\n")
	codeStyle := lipgloss.NewStyle().
		Background(ColorPrimary).
		Foreground(lipgloss.Color("0")).
		Bold(true).
		Padding(0, 1)
	b.WriteString("Room Code: " + codeStyle.Render(l.roomCode) + "\n")
	b.WriteString(HelpStyle.Render(l.roomName) + "\n")

	// Show server address in local mode
	if l.serverIP != "" {
		b.WriteString(codeStyle.Render("IP: "+l.serverIP) + "\n")
	}

	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("Players (%d/%d):\n", len(l.players), l.maxPlayers))
	for i, p := range l.players {
		prefix := "  "
		if i == 0 {
			prefix = "* "
		}
		b.WriteString(prefix + p.Name + "\n")
	}
	b.WriteString("\n")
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
