package agents

import "charm.land/lipgloss/v2"

var (
	frameStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("#38BDF8")).
			Padding(0, 1)

	footerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#94A3B8")).
			Height(1).
			MaxHeight(1)
)
