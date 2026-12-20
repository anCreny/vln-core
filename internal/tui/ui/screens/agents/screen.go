package agents

import (
	"github.com/anCreny/vln-core/internal/tui/entity"
	monitorclient "github.com/anCreny/vln-core/internal/tui/monitor-client"
	uientity "github.com/anCreny/vln-core/internal/tui/ui/entity"
)

func New(info entity.CoreInfo, messagesCh chan<- any, client *monitorclient.Client) uientity.Screen {
	screen := uientity.Screen{
		Label: uientity.ScreenLabelAgents,
	}

	model := newModel(info)
	process := newProcess(client, messagesCh)

	screen.Model = model
	screen.Process = process

	return screen
}
