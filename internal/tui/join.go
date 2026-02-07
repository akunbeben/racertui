package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type JoinRoomModel struct {
	codeInput textinput.Model
	nameInput textinput.Model
	focused   int
	err       string
}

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

func (j *JoinRoomModel) Update(msg tea.KeyMsg) (code, name string, cancel bool, cmd tea.Cmd) {
	switch msg.String() {
	case "tab", "down":
		if j.focused == 0 {
			j.focused = 1
			j.codeInput.Blur()
			j.nameInput.Focus()
		}
	case "shift+tab", "up":
		if j.focused == 1 {
			j.focused = 0
			j.nameInput.Blur()
			j.codeInput.Focus()
		}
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
	case "esc":
		return "", "", true, nil
	}

	if j.focused == 0 {
		j.codeInput, cmd = j.codeInput.Update(msg)
	} else {
		j.nameInput, cmd = j.nameInput.Update(msg)
	}
	return "", "", false, cmd
}

func (j *JoinRoomModel) SetError(err string) {
	j.err = err
}

func (j *JoinRoomModel) View() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render("JOIN ROOM") + "\n\n")
	b.WriteString("Room Code:\n")
	b.WriteString(j.codeInput.View() + "\n\n")
	b.WriteString("Your Name:\n")
	b.WriteString(j.nameInput.View() + "\n\n")
	if j.err != "" {
		b.WriteString(lipgloss.NewStyle().Foreground(ColorError).Render(j.err) + "\n\n")
	}
	b.WriteString(HelpStyle.Render("tab: next field • enter: join • esc: back"))
	return b.String()
}

func (j *JoinRoomModel) Init() tea.Cmd {
	return textinput.Blink
}
