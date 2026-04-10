package ui

import "github.com/charmbracelet/lipgloss"

var (
	colorPrimary   = lipgloss.Color("#7C3AED")
	colorSecondary = lipgloss.Color("#A78BFA")
	colorMuted     = lipgloss.Color("#6B7280")
	colorBg        = lipgloss.Color("#1F2937")
	colorSurface   = lipgloss.Color("#374151")
	colorDanger = lipgloss.Color("#EF4444")
	colorSuccess   = lipgloss.Color("#10B981")
	colorHighlight = lipgloss.Color("#FBBF24")

	styleSidebar = lipgloss.NewStyle().
			BorderRight(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(colorSurface).
			Padding(1, 1)

	styleEditor = lipgloss.NewStyle().
			Padding(1, 2)

	styleTitle = lipgloss.NewStyle().
			Foreground(colorPrimary).
			Bold(true)

	styleDate = lipgloss.NewStyle().
			Foreground(colorSecondary).
			Bold(true)

	styleMuted = lipgloss.NewStyle().
			Foreground(colorMuted)

	styleCalDay = lipgloss.NewStyle().
			Width(5).
			Align(lipgloss.Center)

	styleCalToday = lipgloss.NewStyle().
			Width(5).
			Align(lipgloss.Center).
			Foreground(colorHighlight).
			Bold(true)

	styleCalSelected = lipgloss.NewStyle().
				Width(5).
				Align(lipgloss.Center).
				Foreground(colorBg).
				Background(colorPrimary).
				Bold(true)

	styleCalHasEntry = lipgloss.NewStyle().
				Width(5).
				Align(lipgloss.Center).
				Foreground(colorSuccess)

	styleStatusBar = lipgloss.NewStyle().
			Foreground(colorMuted).
			Padding(0, 1)

	styleHelp = lipgloss.NewStyle().
			Foreground(colorMuted)

	styleSearchMatch = lipgloss.NewStyle().
				Foreground(colorHighlight)

	styleError = lipgloss.NewStyle().
			Foreground(colorDanger).
			Bold(true)
)
