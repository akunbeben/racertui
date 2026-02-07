package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type JoinRoomModel struct {
	codeInput    textinput.Model
	addressInput textinput.Model
	nameInput    textinput.Model
	focused      int
	err          string
	localMode    bool
}

func NewJoinRoomModel(localMode bool) *JoinRoomModel {
	if localMode {
		// Local mode: input IP:port
		addr := textinput.New()
		addr.Placeholder = "localhost:52716"
		addr.CharLimit = 50
		addr.Width = 25
		addr.Focus()

		name := textinput.New()
		name.Placeholder = "Your Name"
		name.CharLimit = 20
		name.Width = 20

		return &JoinRoomModel{
			addressInput: addr,
			nameInput:    name,
			localMode:    true,
		}
	}

	// Online mode: input room code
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
		localMode: false,
	}
}

func (j *JoinRoomModel) Update(msg tea.KeyMsg) (code, address, name string, cancel bool, cmd tea.Cmd) {
	switch msg.String() {
	case "tab", "down":
		if j.focused == 0 {
			j.focused = 1
			if j.localMode {
				j.addressInput.Blur()
			} else {
				j.codeInput.Blur()
			}
			j.nameInput.Focus()
		}
	case "shift+tab", "up":
		if j.focused == 1 {
			j.focused = 0
			j.nameInput.Blur()
			if j.localMode {
				j.addressInput.Focus()
			} else {
				j.codeInput.Focus()
			}
		}
	case "enter":
		name := strings.TrimSpace(j.nameInput.Value())
		if j.localMode {
			address := strings.TrimSpace(j.addressInput.Value())
			if len(address) > 0 && len(name) > 0 {
				return "", address, name, false, nil
			}
			if len(address) == 0 {
				j.err = "Enter IP:port (e.g., localhost:52716)"
			}
		} else {
			code := strings.ToUpper(strings.TrimSpace(j.codeInput.Value()))
			if len(code) == 6 && len(name) > 0 {
				return code, "", name, false, nil
			}
			if len(code) != 6 {
				j.err = "Room code must be 6 characters"
			}
		}
		if len(name) == 0 {
			j.err = "Please enter your name"
		}
	case "esc":
		return "", "", "", true, nil
	}

	if j.focused == 0 {
		if j.localMode {
			j.addressInput, cmd = j.addressInput.Update(msg)
		} else {
			j.codeInput, cmd = j.codeInput.Update(msg)
		}
	} else {
		j.nameInput, cmd = j.nameInput.Update(msg)
	}
	return "", "", "", false, cmd
}

func (j *JoinRoomModel) SetError(err string) {
	j.err = err
}

func (j *JoinRoomModel) View() string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render("JOIN ROOM") + "\n\n")

	if j.localMode {
		b.WriteString("Server (IP:port):\n")
		b.WriteString(j.addressInput.View() + "\n\n")
		b.WriteString(HelpStyle.Render("Example: localhost:52716") + "\n\n")
	} else {
		b.WriteString("Room Code:\n")
		b.WriteString(j.codeInput.View() + "\n\n")
	}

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
