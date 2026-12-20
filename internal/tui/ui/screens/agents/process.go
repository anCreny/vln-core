package agents

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/anCreny/vln-core/internal/tui/entity"
	monitorclient "github.com/anCreny/vln-core/internal/tui/monitor-client"
	"github.com/anCreny/vln-core/internal/tui/ui/message"
)

type Process struct {
	client *monitorclient.Client

	cancelFn func()

	done chan struct{}
	wg   sync.WaitGroup

	messagesCh chan<- any
}

func newProcess(client *monitorclient.Client, messagesCh chan<- any) *Process {
	return &Process{
		done:       make(chan struct{}),
		client:     client,
		messagesCh: messagesCh,
	}
}

func (p *Process) Start(params ...any) error {
	ctx, cancel := context.WithCancel(context.Background())
	p.cancelFn = cancel

	stream, err := p.client.WatchMonitor(ctx)
	if err != nil {
		return fmt.Errorf("ошибка подключения к стриму мониторинга: %w", err)
	}

	p.wg.Go(func() {
		for {
			select {
			case <-p.done:
				return
			case data, ok := <-stream:
				if !ok {
					slog.Info("стрим мониторинга закрылся")
					p.messagesCh <- message.Exit{
						Err: errors.New("ядро остановлено"),
					}
					return
				}

				programMsg := monitorDataFromEntity(data)

				p.messagesCh <- programMsg
			}
		}
	})

	return nil
}

func (p *Process) Stop() {
	close(p.done)
	p.wg.Wait()
	p.cancelFn()
	p.done = make(chan struct{})
}

// === UTILS ===

func monitorDataFromEntity(data entity.MonitorData) message.MonitorData {
	var msg message.MonitorData

	for _, agent := range data.ConnectedAgents {
		msg.ConnectedAgents = append(msg.ConnectedAgents, message.AgentData{
			MAC:          agent.MAC,
			VirtualIP:    agent.VirtualIP,
			TotalIn:      agent.TotalIn,
			TotalOut:     agent.TotalOut,
			InPerSecond:  agent.InPerSecond,
			OutPerSecond: agent.OutPerSecond,
			Ping:         agent.Ping,
		})
	}

	return msg
}
