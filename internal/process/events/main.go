package events

import (
	"log/slog"
	"sync"
)

type EventSystem struct {
	buffer chan Event

	stop chan struct{}

	readers []chan Event
	mu      sync.RWMutex
	wg      sync.WaitGroup

	logger *slog.Logger
}

func New(logger *slog.Logger, bufferCapacity uint) *EventSystem {
	es := &EventSystem{
		logger: logger,
		stop:   make(chan struct{}),
		buffer: make(chan Event, bufferCapacity),
	}

	es.wg.Add(1)
	go func() {
		defer es.wg.Done()
		for {
			event, ok := <-es.buffer
			if !ok {
				return
			}

			es.mu.RLock()
			for _, r := range es.readers {
				select {
				case r <- event:
				default:
				}
			}
			es.mu.RUnlock()

		}
	}()

	return es
}

func (e *EventSystem) Close() {
	// останавливаем запись
	close(e.stop)

	// останавливаем распределение записи
	close(e.buffer)

	// дожидаемся, пока запись действительно
	// остановится, ибо могли остаться записи
	// в буферизированном канале
	e.wg.Wait()

	// очищаем список читателей
	e.mu.Lock()
	for _, r := range e.readers {
		close(r)
	}
	clear(e.readers)
	e.mu.Unlock()
}
