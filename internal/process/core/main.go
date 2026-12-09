package core

import (
	"log/slog"
	"net"
	"sync"

	"github.com/anCreny/vln-core/internal/process/events"

	"github.com/songgao/packets/ethernet"
)

type Core struct {
	agents   map[[6]byte]chan ethernet.Frame
	agentsMu sync.RWMutex
	agentsWg sync.WaitGroup

	listener net.Listener

	virtualNetwork VirtualNetworkModule
	linkKey        LinkKeyModule

	eventWriter events.EventWriter

	mtu int

	logger *slog.Logger
}

func New(virtualNetwork VirtualNetworkModule, linkKey LinkKeyModule, eventWriter events.EventWriter, mtu int, logger *slog.Logger) *Core {
	return &Core{
		virtualNetwork: virtualNetwork,
		mtu:            mtu,
		linkKey:        linkKey,
		eventWriter:    eventWriter,
		logger:         logger.With("author", SlogAuthor),
		agents:         make(map[[6]byte]chan ethernet.Frame),
	}
}

func (c *Core) Close() {
	// первым делом остановим прием
	if c.listener != nil {
		if err := c.listener.Close(); err != nil {
			c.logger.Warn("во время закрытия tcp слушателя произошла ошибка", slog.String("error", err.Error()))
		}
	}
	c.logger.Info("обработка подключений агентов остановлена")

	c.logger.Info("отключение агентов...")

	// закроем всех агентов
	c.agentsMu.Lock()
	for mac, agentCh := range c.agents {
		close(agentCh)
		delete(c.agents, mac)
	}
	c.agentsMu.Unlock()

	c.agentsWg.Wait()

	c.logger.Info("все агенты отключены")
}
