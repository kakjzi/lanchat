package tui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	primaryColor   = lipgloss.Color("#7C3AED") // purple
	secondaryColor = lipgloss.Color("#06B6D4") // cyan
	mutedColor     = lipgloss.Color("#6B7280") // gray
	successColor   = lipgloss.Color("#10B981") // green
	dangerColor    = lipgloss.Color("#EF4444") // red
	bgColor        = lipgloss.Color("#1E1E2E") // dark bg
	surfaceColor   = lipgloss.Color("#2A2A3E") // slightly lighter

	// Sidebar
	sidebarStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(primaryColor).
			Padding(1, 1)

	sidebarTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(primaryColor).
				MarginBottom(1)

	roomItemStyle = lipgloss.NewStyle().
			PaddingLeft(1)

	roomActiveStyle = lipgloss.NewStyle().
			PaddingLeft(1).
			Bold(true).
			Foreground(secondaryColor)

	onlineUserStyle = lipgloss.NewStyle().
			PaddingLeft(1).
			Foreground(successColor)

	// Chat area
	chatBorderStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(primaryColor).
			Padding(0, 1)

	chatHeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(primaryColor).
			Padding(0, 1)

	msgSenderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(secondaryColor)

	msgTimeStyle = lipgloss.NewStyle().
			Foreground(mutedColor)

	msgBodyStyle = lipgloss.NewStyle()

	systemMsgStyle = lipgloss.NewStyle().
			Foreground(mutedColor).
			Italic(true)

	// Input
	inputBorderStyle = lipgloss.NewStyle().
				BorderStyle(lipgloss.RoundedBorder()).
				BorderForeground(primaryColor).
				Padding(0, 1)

	inputActiveStyle = lipgloss.NewStyle().
				BorderStyle(lipgloss.RoundedBorder()).
				BorderForeground(secondaryColor).
				Padding(0, 1)

	// Help bar
	helpStyle = lipgloss.NewStyle().
			Foreground(mutedColor).
			Padding(0, 1)
)
