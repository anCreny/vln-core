package ui

import (
	"fmt"
	"log/slog"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/anCreny/vln-core/internal/tui/ui/entity"
	"github.com/anCreny/vln-core/internal/tui/ui/message"
	"github.com/charmbracelet/x/ansi"
)

type model struct {
	windowSize tea.WindowSizeMsg

	activeScreen  entity.ScreenLabel
	defaultScreen entity.ScreenLabel

	screenMap *map[string]entity.ScreenLabel // карта переходов по кнопкам

	screens *map[entity.ScreenLabel]entity.Screen

	error      error
	fatalError bool
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.error != nil {
		switch msg.(type) {
		// любое нажатие кнопки скрывает error
		case tea.KeyPressMsg:
			if m.fatalError {
				return m, tea.Quit
			}

			m.error = nil
			return m, nil
		}
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.windowSize = msg
	case message.Exit: // Exit присылает процесс активного экрана
		slog.Info("пришел Exit", slog.Any("error", msg.Err))
		switch m.activeScreen {
		case m.defaultScreen: // если прислал главный экран, закрываем весь UI
			m.fatalError = true
			m.error = msg.Err
			return m, nil

		default: // если прислал второстепенный экран, возвращаемся к стандартному
			model, cmd, err := m.changeScreen(m.defaultScreen)
			if err != nil {
				return model, func() tea.Msg {
					return message.ShowError{
						Err:   err,
						Fatal: true,
					}
				}
			}

			if msg.Err != nil {
				model.error = fmt.Errorf("предыдущий экран закрылся с ошибкой: %w", msg.Err)
			}

			return model, cmd
		}
	case tea.KeyPressMsg:
		key := msg.String()

		nextScreen, ok := (*m.screenMap)[key]
		if ok {
			model, cmd, err := m.changeScreen(nextScreen)
			if err != nil {
				return model, func() tea.Msg {
					return message.ShowError{
						Err: err,
					}
				}
			}

			return model, cmd
		}

		switch key {
		case "esc":
			return m, tea.Quit
		}

	case message.ChangeScreenWithParams:
		model, cmd, err := m.changeScreen(msg.NextScreen, msg.Params...)
		if err != nil {
			return model, func() tea.Msg {
				return message.ShowError{
					Err: err,
				}
			}
		}

		return model, cmd

	case message.ShowError:
		m.fatalError = msg.Fatal
		m.error = msg.Err
		return m, nil
	}

	updatedModel, cmd := (*m.screens)[m.activeScreen].ProgramModel().Update(msg)
	(*m.screens)[m.activeScreen].UpdateProgramModel(updatedModel)

	return m, cmd
}

func (m model) changeScreen(to entity.ScreenLabel, params ...any) (model, tea.Cmd, error) {
	active := m.activeScreen

	if active == to {
		return m, nil, nil
	}

	if err := (*m.screens)[to].Start(params...); err != nil {
		slog.Error("ошибка старта процесса", slog.Any("error", err), slog.Any("screen", to))

		return m, nil, fmt.Errorf("произошла ошибка при переходе на экран '%s': %w", to, err)
	}

	(*m.screens)[active].Stop()
	(*m.screens)[active].Flush()

	updatedModel, cmd := (*m.screens)[to].ProgramModel().Update(m.windowSize)

	(*m.screens)[to].UpdateProgramModel(updatedModel)

	slog.Info(fmt.Sprintf("%s -> %s", active, to))

	m.activeScreen = to

	return m, cmd, nil
}

func (m model) View() tea.View {
	v := (*m.screens)[m.activeScreen].ProgramModel().View()

	popup := renderErrorPopup(
		m.error,
		m.fatalError,
		m.windowSize.Width,
		m.windowSize.Height,
	)

	if popup == "" {
		return v
	}

	x := max(0, (m.windowSize.Width-lipgloss.Width(popup))/2)
	y := max(0, (m.windowSize.Height-lipgloss.Height(popup))/2)

	screen := lipgloss.NewCompositor(
		lipgloss.NewLayer(v.Content).Z(0),
		lipgloss.NewLayer(popup).X(x).Y(y).Z(1),
	).Render()

	v.SetContent(screen)

	return v
}

func renderErrorPopup(err error, isFatal bool, windowWidth, windowHeight int) string {
	if err == nil || windowWidth < 3 || windowHeight < 3 {
		return ""
	}

	const minWidth = 40
	const sideLineWidth = 6

	red := lipgloss.Color("#EF4444")
	white := lipgloss.Color("#FFFFFF")
	background := lipgloss.NoColor{}
	hint := " Press any key to dismiss "
	if isFatal {
		hint = " Press any key to quit "
	}

	titleText := " Error "
	if isFatal {
		titleText = " Fatal "
	}

	frame := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(red).
		BorderBackground(background).
		Background(background).
		Foreground(white).
		Align(lipgloss.Center, lipgloss.Center).
		Padding(1, 2)

	// В маленьком терминале уменьшаем отступы.
	if windowWidth < 14 || windowHeight < 5 {
		frame = frame.Padding(0)
	}

	frameWidth, frameHeight := frame.GetFrameSize()

	// Удаляем возможные ANSI-стили, чтобы текст был обычным белым.
	text := strings.TrimSpace(ansi.Strip(err.Error()))
	text = strings.ReplaceAll(text, "\r\n", "\n")

	// Размеры включают рамку и отступы.
	maxWidth := min(100, windowWidth)
	popupWidth := min(
		maxWidth,
		max(
			minWidth,
			lipgloss.Width(text)+frameWidth,
			lipgloss.Width(titleText)+2+sideLineWidth*2,
			lipgloss.Width(hint)+2+sideLineWidth*2,
		),
	)

	if popupWidth < maxWidth &&
		(popupWidth-lipgloss.Width(hint))%2 != 0 {
		popupWidth++
	}

	innerWidth := max(1, popupWidth-frameWidth)
	wrapped := ansi.Wrap(text, innerWidth, "")

	lines := strings.Split(wrapped, "\n")
	maxLines := max(1, windowHeight-frameHeight)

	// Очень большую ошибку ограничиваем высотой терминала.
	if len(lines) > maxLines {
		lines = lines[:maxLines]
		lines[maxLines-1] = ansi.Truncate(
			lines[maxLines-1],
			max(0, innerWidth-1),
			"",
		) + "…"
	}

	popupHeight := min(
		windowHeight,
		max(7, len(lines)+frameHeight),
	)

	dialog := frame.
		Width(popupWidth).
		Height(popupHeight).
		Render(strings.Join(lines, "\n"))

	title := lipgloss.NewStyle().
		Foreground(red).
		Background(background).
		Render(ansi.Truncate(titleText, popupWidth-2, "..."))

	footer := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#94A3B8")).
		Background(background).
		Render(ansi.Truncate(hint, popupWidth-2, "..."))

	dialogWidth := lipgloss.Width(dialog)

	titleX := (dialogWidth - lipgloss.Width(title)) / 2
	footerX := (dialogWidth - lipgloss.Width(footer)) / 2
	footerY := lipgloss.Height(dialog) - 1

	return lipgloss.NewCompositor(
		lipgloss.NewLayer(dialog).Z(0),
		lipgloss.NewLayer(title).
			X(titleX).
			Y(0).
			Z(1),
		lipgloss.NewLayer(footer).
			X(footerX).
			Y(footerY).
			Z(1),
	).Render()
}

func initProgram(defaultScreen entity.ScreenLabel, screenMap map[string]entity.ScreenLabel, screens ...entity.Screen) (*tea.Program, error) {
	mapScreens := make(map[entity.ScreenLabel]entity.Screen, len(screens))

	for _, screen := range screens {
		mapScreens[screen.Label] = screen
	}

	if process, ok := mapScreens[defaultScreen]; ok {
		if err := process.Start(); err != nil {
			return nil, fmt.Errorf("ошибка запуска процесса стандартного экрана: %w", err)
		}
	} else {
		return nil, fmt.Errorf("среди моделей нет той, которую определяет стандартный экран: %s", defaultScreen)
	}

	m := model{
		activeScreen:  defaultScreen,
		defaultScreen: defaultScreen,
		screenMap:     &screenMap,
		screens:       &mapScreens,
	}

	program := tea.NewProgram(m)

	return program, nil
}
