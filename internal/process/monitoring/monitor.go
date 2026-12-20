package monitoring

import (
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"sync"

	"github.com/anCreny/vln-core/internal/process/events"
)

type Monitor struct {

	// подключенные к системе агенты.
	// когда агент отключается, он пропадает
	// из этого списка.
	connectedAgents map[[6]byte]*AgentData
	mu              sync.RWMutex

	// регистратор читателей для
	// мониторинговой системы событий,
	// чтобы получать все события,
	// отправленные в мониторинг
	reg events.Registrator

	// писатель в серверную систему событий,
	// чтобы отправлять в всем подписчикам системы
	// через grpc актуальное состояние подключенных агентов.
	writer events.EventWriter

	stop chan struct{}
	wg   sync.WaitGroup

	// данный канал не буферезированный.
	// нужен он для оповещения о том, что данные
	// любого из агентов изменились и необходимо
	// оповестить об этом всех подписчиков
	// соотв. события.
	updated chan struct{}

	logger *slog.Logger
}

func NewMonitor(reg events.Registrator, writer events.EventWriter, logger *slog.Logger) *Monitor {
	return &Monitor{
		reg:             reg,
		writer:          writer,
		stop:            make(chan struct{}),
		updated:         make(chan struct{}),
		connectedAgents: make(map[[6]byte]*AgentData),
		logger:          logger.With("system", slog.StringValue("monitoring")),
	}
}

func (m *Monitor) StartCollectData() error {
	reader, unReg, err := m.reg.RegisterReader()
	if err != nil {
		if errors.Is(err, events.ErrSystemExit) {
			return fmt.Errorf("система событий отключена")
		}

		return fmt.Errorf("непредвиденная ошибка: %w", err)
	}

	m.startListenUpdate()

	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		defer unReg()
		for {
			select {
			case <-m.stop:
				return
			case event, ok := <-reader:
				if !ok {
					return
				}

				switch payload := event.Payload.(type) {
				case events.AgentConnected:
					m.processAgentConnectedEvent(event.MAC, payload.VirtualIP)
					m.notifyUpdate()

				case events.AgentDisconnected:
					m.processAgentDisconnectedEvent(event.MAC)
					m.notifyUpdate()

					m.writer.WriteEventWithoutLost(event)
				// отправляем ивент серверным стримам,
				// чтобы закрыть читающие кадры каналы
				case events.AgentOutcomeFrame:
					m.mu.RLock()
					agent, ok := m.connectedAgents[event.MAC]

					if !ok {
						m.mu.RUnlock()
						continue
					}

					select {
					case agent.outcomeStreamCh <- payload.Frame:
					default:
					}
					m.mu.RUnlock()

				case events.AgentIncomeFrame:
					m.mu.RLock()
					agent, ok := m.connectedAgents[event.MAC]

					if !ok {
						m.mu.RUnlock()
						continue
					}

					select {
					case agent.incomeStreamCh <- payload.Frame:
					default:
					}
					m.mu.RUnlock()
				case events.Ping:
					m.mu.RLock()
					agent, ok := m.connectedAgents[event.MAC]
					m.mu.RUnlock()

					if ok {
						agent.UpdatePing(payload.Duration)
						m.notifyUpdate()
					}

				default:
					m.logger.Warn(fmt.Sprintf("пришел неизвестный тип события: %T", event.Payload))
				}
			}
		}
	}()

	return nil
}

func (m *Monitor) processAgentConnectedEvent(MAC [6]byte, virtualIP netip.Addr) {
	m.mu.Lock()
	defer m.mu.Unlock()

	agent := m.newAgentData(MAC, virtualIP, m.notifyUpdate)

	m.connectedAgents[MAC] = agent

	m.notifyUpdate()
}

func (m *Monitor) processAgentDisconnectedEvent(MAC [6]byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if agent, ok := m.connectedAgents[MAC]; ok {
		close(agent.incomeStreamCh)
		close(agent.outcomeStreamCh)
		close(agent.stop)
	}
	delete(m.connectedAgents, MAC)

	m.notifyUpdate()
}

func (m *Monitor) Close() {
	// сначала закроем прием событий и обновления
	close(m.stop)

	// дождемся его завершения
	m.wg.Wait()

	close(m.updated)

	// закроем и очистим всех подключенных агентов
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, agent := range m.connectedAgents {
		close(agent.incomeStreamCh)
		close(agent.outcomeStreamCh)
		close(agent.stop)
	}
}
