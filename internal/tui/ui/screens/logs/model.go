package logs

import (
	"charm.land/bubbles/v2/viewport"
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

func (m *Model) Flush() {
	m.programModel = newProgramModel()
}

func (m *Model) ProgramModel() tea.Model {
	return m.programModel
}

type model struct {
	width  int
	height int

	fileContent string
	loaded      bool

	v viewport.Model
}

func newProgramModel() model {

	v := viewport.New()

	v.SetContent("Загрузка логов...")

	v.MouseWheelEnabled = true

	return model{
		v: v,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		atBottom := m.v.AtBottom()

		m.width = msg.Width
		m.height = msg.Height

		frameWidth, frameHeight := frameStyle.GetFrameSize()

		// Одна строка экрана зарезервирована под футер.
		m.v.SetWidth(max(0, m.width-frameWidth))
		m.v.SetHeight(max(0, m.height-1-frameHeight))

		if atBottom {
			m.v.GotoBottom()
		}

		return m, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "G":
			m.v.GotoBottom()
			return m, nil
		case "U":
			m.v.GotoTop()
			return m, nil
		}

	case message.AddLogContent:
		m.fileContent += string(msg.Content)
		return m, nil

	case message.FileLoaded:
		m.loaded = true
	}

	return m, nil
}

func (m model) View() tea.View {
	view := tea.NewView("")
	view.AltScreen = true

	if m.width < 5 || m.height < 4 {
		view.SetContent("Слишком маленькое окно терминала")
		return view
	}

	if !m.loaded {
		view.SetContent(lipgloss.JoinVertical(lipgloss.Center, m.v.View()))
		return view
	}

	m.v.SetContent(m.fileContent)

	bodyHeight := m.height - 1

	body := frameStyle.
		Width(m.width).
		MaxWidth(m.width).
		Height(bodyHeight).
		MaxHeight(bodyHeight).
		Render(m.v.View())

	frameWidth := lipgloss.Width(body)

	if frameWidth > 2 {
		title := lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#94D2BD")).
			Background(lipgloss.Color("#181818")).
			MaxWidth(frameWidth - 2).
			MaxHeight(1).
			Render(" Logs ")

		x := (frameWidth - lipgloss.Width(title)) / 2

		body = lipgloss.NewCompositor(
			lipgloss.NewLayer(body).Z(0),
			lipgloss.NewLayer(title).X(x).Y(0).Z(1),
		).Render()
	}

	footer := footerStyle.
		Width(m.width).
		MaxWidth(m.width).
		Render(" ↑/↓ - прокрутка · G - вниз · U - вверх | (A)gents | esc - выход ")

	view.SetContent(lipgloss.JoinVertical(
		lipgloss.Left,
		body,
		footer,
	))

	return view
}
