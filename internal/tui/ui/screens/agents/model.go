package agents

import (
	"fmt"
	"net"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/anCreny/vln-core/internal/tui/entity"
	uientity "github.com/anCreny/vln-core/internal/tui/ui/entity"
	"github.com/anCreny/vln-core/internal/tui/ui/message"
)

type Model struct {
	programModel tea.Model

	info entity.CoreInfo
}

func newModel(info entity.CoreInfo) *Model {
	return &Model{
		programModel: newProgramModel(info),
		info:         info,
	}
}

func (m *Model) UpdateProgramModel(model tea.Model) {
	m.programModel = model
}

func (m *Model) ProgramModel() tea.Model {
	return m.programModel
}

func (m *Model) Flush() {
	m.programModel = newProgramModel(m.info)
}

type programModel struct {
	width  int
	height int

	table  table.Model
	agents []message.AgentData

	showHelp bool

	info entity.CoreInfo
}

func (m programModel) Init() tea.Cmd {
	return nil
}

func (m programModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		frameWidth, frameHeight := frameStyle.GetFrameSize()

		innerWidth := max(0, m.width-frameWidth)
		innerHeight := max(0, m.bodyHeight()-frameHeight)

		m.table.SetColumns(columnsFor(innerWidth))
		m.table.SetWidth(innerWidth)
		m.table.SetHeight(innerHeight)

	case tea.KeyPressMsg:
		switch msg.String() {
		case "?": // открыть справку
			m.showHelp = !m.showHelp
			return m, nil
		case "I":
			if !m.showHelp {
				if len(m.table.Rows()) > 0 {
					pickAgentIndex := m.table.Cursor()

					pickAgent := m.agents[pickAgentIndex]
					return m, func() tea.Msg {
						return message.ChangeScreenWithParams{
							NextScreen: uientity.ScreenLabelFrames,
							Params:     []any{pickAgent.MAC, message.FrameDirectionIncome},
						}
					}
				}
			}

		case "O":
			if !m.showHelp {
				if len(m.table.Rows()) > 0 {
					pickAgentIndex := m.table.Cursor()

					pickAgent := m.agents[pickAgentIndex]
					return m, func() tea.Msg {
						return message.ChangeScreenWithParams{
							NextScreen: uientity.ScreenLabelFrames,
							Params:     []any{pickAgent.MAC, message.FrameDirectionOutcome},
						}
					}
				}
			}
		}
	case message.MonitorData:
		agents := msg.ConnectedAgents

		var rows []table.Row

		for _, agent := range agents {
			pingStr := "-"
			if agent.Ping > 0 {
				pingStr = fmt.Sprintf("%d ms", agent.Ping)
			}
			rows = append(rows, table.Row{
				net.HardwareAddr(agent.MAC[:]).String(),
				agent.VirtualIP.String(),
				fmt.Sprintf("↓%d", agent.TotalIn),
				fmt.Sprintf("%d/s", agent.InPerSecond),
				fmt.Sprintf("↑%d", agent.TotalOut),
				fmt.Sprintf("%d/s", agent.OutPerSecond),
				pingStr,
			})
		}

		m.agents = agents

		m.table.SetRows(rows)

		return m, nil
	}

	if m.showHelp {
		return m, nil
	}

	// Остальные события передаём viewport:
	// он сам обрабатывает стрелки, PageUp и PageDown.
	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)

	return m, cmd
}

func newProgramModel(info entity.CoreInfo) programModel {
	t := table.New(table.WithFocused(true))

	s := table.DefaultStyles()

	s.Cell = lipgloss.NewStyle().Padding(0, 1)

	s.Header = lipgloss.NewStyle().
		Padding(0, 1).
		Bold(true).
		Foreground(lipgloss.Color("#38BDF8"))

	s.Selected = lipgloss.NewStyle().
		Background(lipgloss.Color("#2563EB")).
		Foreground(lipgloss.Color("#FFFFFF"))

	t.SetStyles(s)

	return programModel{
		table: t,
		info:  info,
	}
}

func (m programModel) View() tea.View {
	v := tea.NewView("")
	v.AltScreen = true

	header := m.headerView()
	bodyHeight := m.bodyHeight()

	body := frameStyle.
		Width(m.width).
		MaxWidth(m.width).
		Height(bodyHeight).
		MaxHeight(bodyHeight).
		Render(m.table.View())

	frameWidth := lipgloss.Width(body)

	if frameWidth > 2 {
		title := lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#94D2BD")).
			Background(lipgloss.Color("#181818")).
			MaxWidth(frameWidth - 2).
			MaxHeight(1).
			Render(fmt.Sprintf(
				" Connected agents [%d] ",
				len(m.table.Rows()),
			))

		x := (frameWidth - lipgloss.Width(title)) / 2

		body = lipgloss.NewCompositor(
			lipgloss.NewLayer(body).Z(0),
			lipgloss.NewLayer(title).X(x).Y(0).Z(1),
		).Render()
	}

	footer := footerStyle.
		Width(m.width).
		MaxWidth(m.width).
		Render(" ↑/↓ - выбор агента · (I)nput · (O)utput | (L)ogs | esc - выход | ? - справка")

	screen := lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		body,
		footer,
	)

	if m.showHelp && m.width > 0 && m.height > 0 {
		text := `Справка

↑ / ↓ - Выбор подключенного агента
I     - Посмотреть поток кадров, которые приходят от агента
O     - Посмотреть поток кадров, которые уходят агенту
L     - Открыть логи ядра
esc   - Выход из программы

q — закрыть справку`

		dialog := lipgloss.NewStyle().
			Width(min(70, m.width)).
			MaxHeight(m.height).
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("#38BDF8")).
			Background(lipgloss.Color("#1E293B")).
			Foreground(lipgloss.Color("#E2E8F0")).
			BorderForeground(lipgloss.Color("#38BDF8")).
			Padding(1, 2).
			Render(text)

		x := max(0, (m.width-lipgloss.Width(dialog))/2)
		y := max(0, (m.height-lipgloss.Height(dialog))/2)

		screen = lipgloss.NewCompositor(
			lipgloss.NewLayer(screen).Z(0),
			lipgloss.NewLayer(dialog).X(x).Y(y).Z(1),
		).Render()
	}

	v.SetContent(screen)

	return v
}
