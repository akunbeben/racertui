package tui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	ColorPrimary   = lipgloss.Color("86")  // Cyan
	ColorSecondary = lipgloss.Color("241") // Gray
	ColorSuccess   = lipgloss.Color("82")  // Green
	ColorError     = lipgloss.Color("196") // Red
	ColorWarning   = lipgloss.Color("214") // Yellow

	// Styles
	TitleStyle = lipgloss.NewStyle().
			Foreground(ColorPrimary).
			Bold(true).
			Padding(1, 0)

	MenuItemStyle = lipgloss.NewStyle().
			PaddingLeft(2)

	SelectedItemStyle = lipgloss.NewStyle().
				Foreground(ColorPrimary).
				Bold(true).
				PaddingLeft(2)

	HelpStyle = lipgloss.NewStyle().
			Foreground(ColorSecondary).
			Italic(true)
)

// CenterLayout centers content box in the terminal
// The content box is centered, but text inside remains left-aligned
func CenterLayout(width, height int, content string) string {
	// First, wrap content in a box that's left-aligned internally
	contentBox := lipgloss.NewStyle().
		Align(lipgloss.Left).
		Render(content)

	// Then center that box in the terminal
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, contentBox)
}
