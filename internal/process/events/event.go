package events

import "net/netip"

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

// пришел кадр от агента в отформатированном виде
type AgentIncomeFrameString struct {
	FrameStr string
}

// отправлен кадр агенту в отформатированном виде
type AgentOutcomeFrameString struct {
	FrameStr string
}

type AgentDataUpdated struct {
	Agents []AgentData
}

// данные о состоянии подключенного агента обновлены
type AgentData struct {
	MAC                [6]byte
	VirtualIP          string
	TotalIncoming      int64
	IncomingPerSecond  int32
	TotalOutcoming     int64
	OutcomingPerSecond int32
}
