package agent

import "errors"

// command
var (
	CommandErrStreamDown = errors.New("поток работы с командами не запущен")
	CommandErrStreamBusy = errors.New("буфер принятия команд заполнен")
)

// agent
var (
	AgentErrStoped = errors.New("агент остановлен")
)
