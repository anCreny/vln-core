package monitoring

import (
	"net/netip"
	"sync/atomic"
	"time"

	"github.com/anCreny/vln-core/internal/process/events"
)

type AgentData struct {
	MAC       [6]byte
	VirtualIP netip.Addr // виртуальный адрес в виртуальной сети ядра

	// BufferLength int // текущий размер буффера для записи агента  TODO: добавить событие и придумать где его отправлять правильно

	IncomeTotal  atomic.Int64 // сколько за все время пришло пакетов от этого агента
	OutcomeTotal atomic.Int64 // сколько за все время было отправлено агенту пакетов

	// служебные поле для рассчета пакетов в секунду
	incomeCount  atomic.Int32
	outcomeCount atomic.Int32

	IncomePerSecond  atomic.Int32 // приходящие пакеты в секунду
	OutcomePerSecond atomic.Int32 // исходящие пакеты в секунду

	Ping atomic.Int32 // Ping до агента (1RTT)

	LastPingSend time.Time

	incomeStreamCh  chan []byte
	outcomeStreamCh chan []byte
	stop            chan struct{}
}

func (d *AgentData) ConvertToEventPayload() events.AgentData {
	return events.AgentData{
		MAC:                d.MAC,
		VirtualIP:          d.VirtualIP.String(),
		TotalIncoming:      d.IncomeTotal.Load(),
		TotalOutcoming:     d.OutcomeTotal.Load(),
		IncomingPerSecond:  d.IncomePerSecond.Load(),
		OutcomingPerSecond: d.OutcomePerSecond.Load(),
		Ping:               d.Ping.Load(),
	}
}

func (d *AgentData) UpdatePing(pingDuration time.Duration) {
	ping := pingDuration.Milliseconds()

	d.Ping.Store(int32(ping))
}

func (m *Monitor) newAgentData(mac [6]byte, addr netip.Addr, notifyUpdateFn func()) *AgentData {
	agent := &AgentData{
		MAC:             mac,
		VirtualIP:       addr,
		incomeStreamCh:  make(chan []byte, 1000),
		outcomeStreamCh: make(chan []byte, 1000),
		stop:            make(chan struct{}),
	}

	// приходящие от агента кадры
	go func() {
		for {
			frame, ok := <-agent.incomeStreamCh
			if !ok {
				return
			}

			agent.IncomeTotal.Add(1)
			agent.incomeCount.Add(1) // для замеров в секунду

			// отправляем всем подписчикам свежие кадры, пришедшие от агента
			m.writer.WriteEventWithoutLost(events.Event{
				MAC: mac,
				Payload: events.AgentIncomeFrame{
					Frame: frame,
				},
			})

			notifyUpdateFn()

		}

	}()

	// уходящие агенту кадры
	go func() {
		for {
			frame, ok := <-agent.outcomeStreamCh
			if !ok {
				return
			}

			agent.OutcomeTotal.Add(1)
			agent.outcomeCount.Add(1) // для замеров в секунду

			// отправляем всем подписчикам свежие кадры, отправленные агенту
			m.writer.WriteEventWithoutLost(events.Event{
				MAC: mac,
				Payload: events.AgentOutcomeFrame{
					Frame: frame,
				},
			})

			notifyUpdateFn()
		}
	}()

	go func() {
		period := 1 * time.Second
		for {

			agent.OutcomePerSecond.Store(agent.outcomeCount.Swap(0))
			agent.IncomePerSecond.Store(agent.incomeCount.Swap(0))

			notifyUpdateFn()

			select {
			case <-time.After(period):
			case <-agent.stop:
				return
			}
		}
	}()

	return agent
}
