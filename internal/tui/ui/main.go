package ui

import (
	"fmt"
	"sync"

	tea "charm.land/bubbletea/v2"
	"github.com/anCreny/vln-core/internal/tui/entity"
	monitorclient "github.com/anCreny/vln-core/internal/tui/monitor-client"
	uientity "github.com/anCreny/vln-core/internal/tui/ui/entity"
	"github.com/anCreny/vln-core/internal/tui/ui/screens/agents"
	"github.com/anCreny/vln-core/internal/tui/ui/screens/frames"
	"github.com/anCreny/vln-core/internal/tui/ui/screens/logs"
)

type UI struct {
	program *tea.Program

	done chan struct{}
	wg   sync.WaitGroup
}

func New(info entity.CoreInfo, client *monitorclient.Client) (*UI, error) {

	messagesCh := make(chan any, 100)

	agentsScreen := agents.New(info, messagesCh, client)
	logsScreen := logs.New(info.LogFilePath, messagesCh)
	framesScreen := frames.New(client, messagesCh)

	screenMap := map[string]uientity.ScreenLabel{
		"A": uientity.ScreenLabelAgents,
		"L": uientity.ScreenLabelLogs,
	}

	program, err := initProgram(uientity.ScreenLabelAgents, screenMap, agentsScreen, logsScreen, framesScreen)
	if err != nil {
		return nil, fmt.Errorf("ошибка инициализации программы: %w", err)
	}

	ui := &UI{
		program: program,
		done:    make(chan struct{}),
	}

	ui.wg.Go(func() {
		for {
			select {
			case <-ui.done:
				return
			case msg := <-messagesCh:
				program.Send(msg)
			}
		}
	})

	return ui, nil
}

// Запускает отрисовку интерфейса.
// Блокируется до выхода из интерфейса.
func (u *UI) Render() error {
	_, err := u.program.Run()
	return err
}

func (u *UI) UpdateConnectedAgents(data entity.MonitorData) {
	u.program.Send(data)
}

func (u *UI) Close() {
	close(u.done)
	u.program.Quit()
	u.program.Wait()
}
