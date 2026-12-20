package agents

import (
	"strconv"
	"strings"

	"charm.land/bubbles/v2/table"
	"charm.land/lipgloss/v2"
)

func (m programModel) bodyHeight() int {
	return max(0, m.height-lipgloss.Height(m.headerView())-1)
}

func columnsFor(width int) []table.Column {
	available := max(7, width-7*2)
	unit := available / 7

	return []table.Column{
		{Title: "MAC", Width: unit},
		{Title: "Virtual Address", Width: unit},
		{Title: "Total income", Width: unit},
		{Title: "Income per second", Width: unit},
		{Title: "Total outcome", Width: unit},
		{Title: "Outcome per second", Width: unit},
		{Title: "Ping (1RTT)", Width: unit},
	}
}

func (m programModel) headerView() string {
	if m.width <= 0 {
		return ""
	}

	labelStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFB000")).
		Bold(true).
		Width(20)

	valueStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#E2E8F0"))

	// Длинный путь не должен переноситься и увеличивать высоту.
	lineStyle := lipgloss.NewStyle().
		MaxWidth(m.width).
		PaddingLeft(1).
		MaxHeight(1)

	fields := []struct {
		label string
		value string
	}{
		{"Virtual network:", m.info.VirtualNetwork},
		{"Agent link port:", m.info.AgentLinkPort},
		{"Agent MTU:", strconv.Itoa(m.info.AgentMTU)},
		{"Debug mode:", strconv.FormatBool(m.info.DebugMode)},
		{"Logfile path:", m.info.LogFilePath},
	}

	lines := make([]string, 0, len(fields))

	for _, field := range fields {
		line := labelStyle.Render(field.label) +
			valueStyle.Render(field.value)

		lines = append(lines, lineStyle.Render(line))
	}

	return lipgloss.NewStyle().
		Width(m.width).
		Render(strings.Join(lines, "\n"))
}
