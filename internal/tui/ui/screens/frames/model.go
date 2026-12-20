package frames

import (
	"fmt"
	"strconv"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/anCreny/vln-core/internal/tui/ui/message"
)

type Model struct {
	programModel tea.Model
}

func newModel() *Model {
	return &Model{
		programModel: newProgramModel(),
	}
}

func (m *Model) UpdateProgramModel(model tea.Model) {
	m.programModel = model
}

func (m *Model) ProgramModel() tea.Model {
	return m.programModel
}

func (m *Model) Flush() {
	m.programModel = newProgramModel()
}

type model struct {
	width  int
	height int

	loadedAgentInfo bool
	agentInfo       message.AgentData
	frameDirection  message.FrameDirection

	table table.Model
}

func newProgramModel() model {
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

	return model{table: t}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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

	case message.AgentData: // пришла информация об агенте, нужно обновить
		// если в первый раз, значит нужно пометить, что агент загружен
		m.loadedAgentInfo = true

		m.agentInfo = msg

		return m, nil

	case message.NewFrame:
		frame := msg

		m.table.SetRows(append(m.table.Rows(), table.Row{
			frame.Source,
			frame.Destination,
			frame.Protocol,
			frame.Info,
			strconv.Itoa(int(frame.Length)),
		}))

		return m, nil

	case message.SetDirection:
		m.frameDirection = msg.Direction
		return m, nil
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)

	return m, cmd
}

func (m model) View() tea.View {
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
				" %s ",
				m.frameDirection,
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
		Render(" ↑/↓ - прокрутка | (L)ogs · (A)gents | esc - выход")

	screen := lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		body,
		footer,
	)

	v.SetContent(screen)
	return v
}
