package frames

import (
	monitorclient "github.com/anCreny/vln-core/internal/tui/monitor-client"
	"github.com/anCreny/vln-core/internal/tui/ui/entity"
)

func New(client *monitorclient.Client, messagesCh chan<- any) entity.Screen {
	screen := entity.Screen{
		Label: entity.ScreenLabelFrames,
	}

	model := newModel()
	process := newProcess(client, messagesCh)

	screen.Model = model
	screen.Process = process

	return screen
}
