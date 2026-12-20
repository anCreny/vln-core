package logs

import uientity "github.com/anCreny/vln-core/internal/tui/ui/entity"

func New(logFilePath string, messagesCh chan<- any) uientity.Screen {
	screen := uientity.Screen{
		Label: uientity.ScreenLabelLogs,
	}

	model := newModel()
	process := newProcess(logFilePath, messagesCh)

	screen.Model = model
	screen.Process = process

	return screen
}
