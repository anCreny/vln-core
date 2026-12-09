package core

import (
	"github.com/songgao/packets/ethernet"
)

func (c *Core) ForwardFrame(sourceMac [6]byte, frame ethernet.Frame) {
	if len(frame) < 14 {
		c.logger.Warn("пришел кадр неверного формата")
		return
	}

	c.agentsMu.RLock()
	defer c.agentsMu.RUnlock()
	destAgentCh, ok := c.agents[[6]byte(frame.Destination())]
	if ok {
		select {
		case destAgentCh <- frame:
		default:
			return
		}
	}

	if frame.Destination()[0]&1 == 0 {
		return
	}

	// значит пришел multicast/broadcast,
	// рассылаем всем, кроме источника
	for mac, agentCh := range c.agents {
		if mac == sourceMac {
			continue
		}

		select {
		case agentCh <- frame:
		default:
		}
	}
}
