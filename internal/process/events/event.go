package events

import (
	"net/netip"
	"time"
)

// событие, передаваемое через систему
type Event struct {
	// идентификатор события
	MAC [6]byte

	// полезные данные события.
	//
	// на основе этого поля определяется
	// тип события с помощью event.Payload.(type)
	Payload any
}

// Структуры для единого понимания
// типов события по полезным данным.

// агент подключился
type AgentConnected struct {
	VirtualIP netip.Addr
}

// агент отключился
type AgentDisconnected struct{}

// пришел кадр от агента
type AgentIncomeFrame struct {
	Frame []byte
}

// отправлен кадр агенту
type AgentOutcomeFrame struct {
	Frame []byte
}

// аналитика обновлена
type AgentDataUpdated struct {
	Agents []AgentData
}

// данные о состоянии подключенного агента обновлены
//
// НЕ СОБЫТИЕ
type AgentData struct {
	MAC                [6]byte
	VirtualIP          string
	TotalIncoming      int64
	IncomingPerSecond  int32
	TotalOutcoming     int64
	OutcomingPerSecond int32
	Ping               int32
}

// Событие об успешно проведенном Ping с агентом
type Ping struct {
	Duration time.Duration
}
