package events

import "slices"

type Registrator interface {
	RegisterReader() (<-chan Event, func(), error)
}

func (e *EventSystem) RegisterReader() (<-chan Event, func(), error) {

	select {
	case <-e.stop:
		return nil, func() {}, ErrSystemExit
	default:
	}

	ch := make(chan Event, 100)

	e.mu.Lock()
	defer e.mu.Unlock()
	e.readers = append(e.readers, ch)

	unReg := func() {
		e.mu.Lock()
		defer e.mu.Unlock()

		for i, r := range e.readers {
			if r == ch {
				e.readers = slices.Delete(e.readers, i, i+1)
				close(ch)
				break
			}
		}
	}

	return ch, unReg, nil
}

type EventWriter interface {

	// Записать событие, чтобы его могли прочитать подписчики.
	//
	// Если буфер записи заполнен, сообщение будет утеряно,
	// и будет возвращена ошибка ErrBufferBusy.
	//
	// Если система событий остановлена, вернет ошибку ErrSystemExit.
	WriteEventWithLost(e Event) error

	// Записать событие, чтобы его смогли прочитать подписчики.
	//
	// Если буфер записи заполнен, запись будет ждать, пока
	// не появится свободное место.
	//
	// Если системы событий остановлена, вернет ошибку ErrSystemExit.
	//
	// Если система событий остановлена во время ожидания записи,
	// так же будет возвращена ошибка ErrSystemExit.
	WriteEventWithoutLost(e Event) error
}

func (es *EventSystem) WriteEventWithLost(e Event) error {
	select {
	case <-es.stop:
		return ErrSystemExit
	default:
	}

	select {
	case es.buffer <- e:
	default:
	}

	return ErrBufferBusy
}

func (es *EventSystem) WriteEventWithoutLost(e Event) error {
	select {
	case <-es.stop:
		return ErrSystemExit
	default:
	}

	es.buffer <- e
	return nil
}
