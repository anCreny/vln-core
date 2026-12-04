package events

import (
	"log/slog"
	"sync"
)

type EventSystem struct {
	bufferCh chan Event

	stop chan struct{}

	readers []chan Event
	mu      sync.RWMutex
	wg      sync.WaitGroup

	logger *slog.Logger
}

func New(logger *slog.Logger) *EventSystem {
	es := &EventSystem{
		bufferCh: make(chan Event, 1000),
		logger:   logger,
		stop:     make(chan struct{}),
	}

	go func() {
		for {
			frame, ok := <-es.bufferCh
			if !ok {
				return
			}

			es.mu.RLock()
			for _, readerCh := range es.readers {
				select {
				case readerCh <- frame:
				default:
				}
			}
			es.mu.RUnlock()
		}
	}()

	return es
}

func (e *EventSystem) Close() {
	// убиваем всех писателей и читателей
	close(e.stop)

	// очищаем список читаталей
	e.mu.Lock()
	clear(e.readers)
	e.mu.Unlock()

	// убиваем транспорт между писателями и читателями
	close(e.bufferCh)
}
