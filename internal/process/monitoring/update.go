package monitoring

import (
	"github.com/anCreny/vln-core/internal/process/core"
	"github.com/anCreny/vln-core/internal/process/events"
)

func (m *Monitor) GetCurrentData() events.AgentDataUpdated {
	var res events.AgentDataUpdated

	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, agent := range m.connectedAgents {
		res.Agents = append(res.Agents, agent.ConvertToEventPayload())
	}

	return res
}

func (m *Monitor) startListenUpdate() {

	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		for {
			select {
			case <-m.stop:
				return
			case _, ok := <-m.updated:
				if !ok {
					return
				}

				// собираем обновление
				freshAgentsData := m.GetCurrentData()

				m.writer.WriteEventWithoutLost(events.Event{
					MAC:     core.EmptyMAC,
					Payload: freshAgentsData,
				})
			}
		}
	}()
}

func (m *Monitor) notifyUpdate() {
	select {
	case <-m.stop:
		return
	default:
	}

	select {
	case m.updated <- struct{}{}:
	default:
	}
}
