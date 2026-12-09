package monitoring

import (
	"net/netip"
	"sync/atomic"
	"time"

	"github.com/anCreny/vln-core/internal/process/events"
	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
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
	}
}

func (m *Monitor) newAgentData(mac [6]byte, addr netip.Addr) *AgentData {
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
				Payload: events.AgentIncomeFrameString{
					FrameStr: gopacket.NewPacket(
						frame,
						layers.LayerTypeEthernet,
						gopacket.Default,
					).String(),
				},
			})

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
				Payload: events.AgentOutcomeFrameString{
					FrameStr: gopacket.NewPacket(
						frame,
						layers.LayerTypeEthernet,
						gopacket.Default,
					).String(),
				},
			})
		}
	}()

	go func() {
		period := 1 * time.Second
		for {

			agent.OutcomePerSecond.Store(agent.outcomeCount.Swap(0))
			agent.IncomePerSecond.Store(agent.incomeCount.Swap(0))

			select {
			case <-time.After(period):
			case <-agent.stop:
				return
			}
		}
	}()

	return agent
}
