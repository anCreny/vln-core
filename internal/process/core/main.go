package core

import (
	"log/slog"
	"net"
	"sync"

	"github.com/anCreny/vln-core/internal/process/core/agent"
	"github.com/anCreny/vln-core/internal/process/events"
)

type Core struct {
	agents   map[[6]byte]*agent.Agent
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
		agents:         make(map[[6]byte]*agent.Agent),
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
	for mac, agent := range c.agents {
		agent.Close("выключение ядра")
		delete(c.agents, mac)
	}
	c.agentsMu.Unlock()

	c.agentsWg.Wait()

	c.logger.Info("все агенты отключены")
}
