package events

type Event interface {

	// возвращает тип события.
	//
	// гарантированно не равен пустой строке.
	Type() eventType

	// возвращает полезную информацию события.
	//
	// позже можно гарантировано сконвертировать в один из типов событий.
	Data() EventData
}

type EventData interface {
	ConevrtToAgentConnectedEventData() (AgentConnectedEventData, bool)
	ConvertToAgentDisconnectedEventData() (AgentDisconnectedEventData, bool)
	ConvertToAgentReceiveFrameEventData() (AgentReceiveFrameEventData, bool)
	ConvertToAgentSendFrameEventData() (AgentSendFrameEventData, bool)
}
