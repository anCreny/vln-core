package events

import "errors"

var (
	WriteErrQueueBusy = errors.New("очередь событий переполнена")
)

var (
	ErrSystemExit = errors.New("система событий остановлена")
)
