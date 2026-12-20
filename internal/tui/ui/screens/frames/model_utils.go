package frames

import (
	"fmt"
	"net"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/table"
	"charm.land/lipgloss/v2"
	"github.com/anCreny/vln-core/internal/tui/ui/message"
)

func (m model) bodyHeight() int {
	return max(0, m.height-lipgloss.Height(m.headerView())-1)
}

func columnsFor(width int) []table.Column {
	available := max(5, width-5*2)
	unit := available / 5

	return []table.Column{
		{Title: "Source", Width: unit},
		{Title: "Destination", Width: unit},
		{Title: "Protocol", Width: unit},
		{Title: "Info", Width: unit + unit/2},
		{Title: "Length", Width: unit},
	}
}

func (m model) headerView() string {
	if m.width <= 0 {
		return ""
	}

	labelStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFB000")).
		Bold(true).
		Width(18)

	valueStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#E2E8F0"))

	// Длинный путь не должен переноситься и увеличивать высоту.
	lineStyle := lipgloss.NewStyle().
		MaxWidth(m.width).
		PaddingLeft(1).
		MaxHeight(1)

	var fields []filed

	if m.loadedAgentInfo {
		fields = []filed{
			{"MAC:", net.HardwareAddr(m.agentInfo.MAC[:]).String()},
			{"Virtual IP:", m.agentInfo.VirtualIP.String()},
		}

		var totalFrames int
		var framesPerSecond int

		switch m.frameDirection {
		case message.FrameDirectionIncome:
			totalFrames = int(m.agentInfo.TotalIn)
			framesPerSecond = int(m.agentInfo.InPerSecond)

		case message.FrameDirectionOutcome:
			totalFrames = int(m.agentInfo.TotalOut)
			framesPerSecond = int(m.agentInfo.OutPerSecond)
		}

		fields = append(
			fields,
			filed{
				"Frames total:", strconv.Itoa(totalFrames),
			},
			filed{
				"Frames rate:", fmt.Sprintf("%d/s", framesPerSecond),
			},
			filed{
				"Ping:", fmt.Sprintf("%d ms", m.agentInfo.Ping),
			})
	} else {
		fields = []filed{
			{"MAC:", "загрузка..."},
			{"Virtual IP:", "загрузка..."},
			{"Frames total:", "загрузка..."},
			{"Frames rate:", "загрузка..."},
			{"Ping:", "загрузка..."},
		}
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

type filed struct {
	label string
	value string
}
