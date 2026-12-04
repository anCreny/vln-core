package events

import "context"

type EventReader interface {
	// Прочитать событие.
	//
	// Блокируется до происхождения одного из:
	//
	// - закрытие переданного контекста.
	//
	// - завершение системы событий.
	//
	// - приход события.
	ReadEvent(ctx context.Context) (Event, error)
}

type EventReaderUser struct {
	readBuffer chan Event
	stop       chan struct{}
}

// На данный момент можно только зарегистрировать
// читателя. Снять его с регистрации нельзя, до
// окончания жизненного цикла системы событий.
func (e *EventSystem) RegisterReader() EventReader {
	reader := &EventReaderUser{
		readBuffer: make(chan Event, 1000),
		stop:       e.stop,
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	e.readers = append(e.readers, reader.readBuffer)

	return reader
}

func (er *EventReaderUser) ReadEvent(ctx context.Context) (Event, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case e, ok := <-er.readBuffer:
		if !ok {
			return nil, ErrSystemExit
		}

		return e, nil
	}
}

type EventWriter interface {
	// Записать событие, чтобы его могли прочитать подписчики.
	//
	// Записывает событие в очередь, если очередь переполнена,
	// возвращается WriteErrQueueBusy.
	//
	// Если система ивентов остановлена, вернет ошибку ErrSystemExit.
	WriteEvent(e Event) error
}

type EventWriterUser struct {
	eventSystemQueue chan Event
	stop             chan struct{}
}

func (e *EventSystem) Writer() EventWriter {
	return &EventWriterUser{
		stop:             e.stop,
		eventSystemQueue: e.bufferCh,
	}
}

func (ew *EventWriterUser) WriteEvent(e Event) error {
	select {
	case <-ew.stop:
		return ErrSystemExit
	default:
		select {
		case ew.eventSystemQueue <- e:
			return nil
		default:
			return WriteErrQueueBusy
		}
	}
}
