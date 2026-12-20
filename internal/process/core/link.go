package core

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"sync"
	"time"

	"github.com/anCreny/vln-core/internal/process/core/agent"
	a "github.com/anCreny/vln-core/internal/process/core/agent"
	"github.com/anCreny/vln-core/internal/process/events"
)

func (c *Core) StartListenTCPConnect(port string) error {
	listener, err := net.Listen("tcp4", net.JoinHostPort("", port))
	if err != nil {
		return fmt.Errorf("ошибка создания слушателя tcp соединений: %w", err)
	}

	c.listener = listener

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				if errors.Is(err, net.ErrClosed) {
					c.logger.Info("принятие tcp соединений завершено")
					return
				}
				c.logger.Warn("произошла ошибка при принятии tcp соединения", slog.String("error", err.Error()))
				continue
			}

			go c.processLink(conn)
		}
	}()

	return nil
}

func (c *Core) processLink(tcpConn net.Conn) {

	virtualSubnet, ok := c.virtualNetwork.GetSubnet()
	if !ok {
		c.logger.Warn("виртуальная сеть переполнена")
		tcpConn.Close()
		return
	}

	releaseSubnetFn := func() {
		c.virtualNetwork.ReleaseSubnet(virtualSubnet)
	}

	// создаем экземпляр агента
	agent := a.New(
		tcpConn,
		virtualSubnet,
		releaseSubnetFn,
	)

	linkKey := c.linkKey.Generate()

	if err := agent.AcceptLink(c.mtu, linkKey); err != nil {
		c.logger.Warn("не удалось начать сопряжение", slog.Any("error", err))
		agent.Close("начало сопряжения провалено")
		return
	}

	if err := agent.WaitTestUDPDatagram(c.mtu, linkKey); err != nil {
		c.logger.Warn("не удалось получить тестовую UDP датаграмму", slog.Any("error", err))
		agent.Close("выяснение UDP порта провалено")
		return
	}

	// заранее формируем события, которые будем отправлять
	agentConnectedEvent := events.Event{
		MAC: agent.MAC,
		Payload: events.AgentConnected{
			VirtualIP: virtualSubnet.Addr(),
		},
	}
	agentDisconnectedEvent := events.Event{
		MAC:     agent.MAC,
		Payload: events.AgentDisconnected{},
	}

	// регистрируем отправку и принятие
	readFrameChan := agent.InitFrameStream(c.mtu, func(frame []byte) {
		c.eventWriter.WriteEventWithLost(events.Event{
			MAC: agent.MAC,
			Payload: events.AgentOutcomeFrame{
				Frame: frame,
			},
		})
	})
	readCommandChan := agent.InitCommandStream(c.mtu)

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			frame, ok := <-readFrameChan
			if !ok {
				agent.Close("закрыт поток передачи кадров")
				return
			}

			c.ForwardFrame(agent.MAC, frame)
			c.eventWriter.WriteEventWithLost(events.Event{
				MAC: agent.MAC,
				Payload: events.AgentIncomeFrame{
					Frame: frame,
				},
			})
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			command, ok := <-readCommandChan
			if !ok {
				agent.Close("закрыт поток передачи команд")
				return
			}

			c.logger.Warn("пришла неизвестная команда от агента", slog.Any("MAC", agent.MAC), slog.String("command", fmt.Sprintf("%T", command.Payload)))
		}
	}()

	c.registerAgent(agent)

	// сообщаем агенту, что сопряжение успешно, можно слать и принимать данные
	if err := agent.ConfirmLink(linkKey); err != nil {
		c.logger.Warn("не удалось завершить сопряжение", slog.Any("error", err))
		c.unregisterAgent(agent)
		return
	}

	// агент успешно зарегестрирован
	c.eventWriter.WriteEventWithoutLost(agentConnectedEvent)
	c.logger.Info("агент подключен", slog.String("MAC", net.HardwareAddr(agent.MAC[:]).String()))
	defer func() {
		c.unregisterAgent(agent)
		c.eventWriter.WriteEventWithoutLost(agentDisconnectedEvent)
		c.logger.Info("агент отключен", slog.String("MAC", net.HardwareAddr(agent.MAC[:]).String()), slog.String("причина", agent.CloseReason()))
	}()

	// после успешной регистрации агента
	// будем слать ему ping для проверки и
	// для справки
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			start := time.Now()
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

			err := agent.Ping(ctx)
			end := time.Since(start)

			cancel()

			if err != nil {
				if errors.Is(err, context.DeadlineExceeded) {
					agent.Close("нет ответа на ping 10 секунд")
					return
				}

				if errors.Is(err, a.AgentErrStoped) {
					return
				}

				continue
			}

			c.eventWriter.WriteEventWithLost(
				events.Event{
					MAC: agent.MAC,
					Payload: events.Ping{
						Duration: end,
					},
				},
			)

			select {
			case <-agent.Done():
				return
			case <-time.After(PingRequestRate):
			}
		}

	}()

	wg.Wait()
}

func (c *Core) registerAgent(a *agent.Agent) {
	c.agentsMu.Lock()
	defer c.agentsMu.Unlock()

	agent, ok := c.agents[a.MAC]
	if ok {
		agent.Close("подключается агент с таким же MAC")
	}

	c.agents[a.MAC] = a
}

func (c *Core) unregisterAgent(a *agent.Agent) {
	c.agentsMu.Lock()
	defer c.agentsMu.Unlock()

	if current, ok := c.agents[a.MAC]; ok && current == a {
		delete(c.agents, a.MAC)
	}

	a.Close("агент отключен")
}
