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

// CenterLayout centers content vertically in the terminal
// Text remains left-aligned
func CenterLayout(width, height int, content string) string {
	// Calculate vertical padding to center content
	contentHeight := lipgloss.Height(content)
	verticalPadding := (height - contentHeight) / 2
	if verticalPadding < 0 {
		verticalPadding = 0
	}

	// Apply vertical padding and left-align horizontally
	return lipgloss.NewStyle().
		PaddingTop(verticalPadding).
		PaddingLeft(2).
		Width(width).
		Align(lipgloss.Left).
		Render(content)
}
