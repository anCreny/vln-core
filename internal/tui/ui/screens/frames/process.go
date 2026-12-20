package frames

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync"

	"github.com/anCreny/vln-core/internal/tui/entity"
	monitorclient "github.com/anCreny/vln-core/internal/tui/monitor-client"
	"github.com/anCreny/vln-core/internal/tui/ui/message"
)

type MAC [6]byte

var EmptyMAC = [6]byte{0, 0, 0, 0, 0, 0}

type Process struct {
	client *monitorclient.Client

	messagesCh chan<- any

	cancelFn func()
	done     chan struct{}
	wg       sync.WaitGroup
}

func newProcess(client *monitorclient.Client, messagesCh chan<- any) *Process {
	return &Process{
		client:     client,
		messagesCh: messagesCh,
		done:       make(chan struct{}),
	}
}

// params:
// params[0] = MAC
// params[1] = entity.FrameDirection
func (p *Process) Start(params ...any) error {
	mac, direction, err := validateParams(params...)
	if err != nil {
		return fmt.Errorf("ошибка валидации параметров: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	p.cancelFn = cancel

	monitorStream, err := p.client.WatchMonitor(ctx)
	if err != nil {
		return fmt.Errorf("ошибка получения стрима мониторинга: %w", err)
	}

	var frameStream <-chan entity.FrameData
	switch direction {
	case message.FrameDirectionIncome:
		stream, err := p.client.WatchAgentIncomingFrames(ctx, mac)
		if err != nil {
			cancel()
			return fmt.Errorf("ошибка получения стрима входящих кадров: %w", err)
		}

		frameStream = stream

	case message.FrameDirectionOutcome:
		stream, err := p.client.WatchAgentOutcomingFrames(ctx, mac)
		if err != nil {
			cancel()
			return fmt.Errorf("ошибка получения стрима исходящих кадров: %w", err)
		}

		frameStream = stream

	default:
		cancel()
		return fmt.Errorf("передано некорректное направление кадров: %v", direction)
	}

	p.messagesCh <- message.SetDirection{
		Direction: direction,
	}

	p.wg.Go(func() {
		for {
			select {
			case <-p.done:
				return
			case frame, ok := <-frameStream:
				if !ok {
					p.messagesCh <- message.Exit{
						Err: errors.New("агент отключен"),
					}
					return
				}

				p.messagesCh <- message.NewFrame{
					Source:      frame.Source,
					Destination: frame.Destination,
					Protocol:    frame.Protocol,
					Length:      frame.Length,
					Info:        frame.Info,
				}
			}
		}
	})

	p.wg.Go(func() {
		for {
			select {
			case <-p.done:
				return
			case data, ok := <-monitorStream:
				if !ok {
					p.messagesCh <- message.Exit{
						Err: errors.New("ядро остановлено"),
					}
					return
				}

				agent, found := findAgentByMac(data.ConnectedAgents, mac)
				if !found {
					p.messagesCh <- message.Exit{
						Err: fmt.Errorf("не найден выбранный агент(%s) среди списка мониторинга", net.HardwareAddr(mac[:]).String()),
					}
					return
				}

				p.messagesCh <- message.AgentData{
					MAC:          agent.MAC,
					VirtualIP:    agent.VirtualIP,
					TotalIn:      agent.TotalIn,
					TotalOut:     agent.TotalOut,
					InPerSecond:  agent.InPerSecond,
					OutPerSecond: agent.OutPerSecond,
					Ping:         agent.Ping,
				}

			}
		}
	})

	return nil
}

func (p *Process) Stop() {
	close(p.done)
	p.cancelFn()
	p.wg.Wait()
	p.done = make(chan struct{})
}

// === UTILS ===

func validateParams(params ...any) (MAC, message.FrameDirection, error) {
	if len(params) < 2 {
		return EmptyMAC, "", fmt.Errorf("переданы не все необходимые параметры")
	}

	mac, ok := params[0].([6]byte)
	if !ok {
		return EmptyMAC, "", fmt.Errorf("первым параметром должен идти MAC типа [6]byte, а пришло %T %v", params[0], params[0])
	}

	direction, ok := params[1].(message.FrameDirection)
	if !ok {
		return EmptyMAC, "", fmt.Errorf("втором параметров должно идти направление кадров типа entity.FrameDirection, а пришло %T %v", params[1], params[1])
	}

	return mac, direction, nil
}

func findAgentByMac(agents []entity.AgentData, mac MAC) (entity.AgentData, bool) {
	for _, agent := range agents {
		if agent.MAC == mac {
			return agent, true
		}
	}

	return entity.AgentData{}, false
}
