package events

import "errors"

var (
	ErrSystemExit = errors.New("система событий остановлена")
	ErrBufferBusy = errors.New("буфер входящих событий переполнен")
)
