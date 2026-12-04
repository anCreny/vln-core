package events

type AgentDisconnectedEvent struct {
	EventData AgentConnectedEventData
}

func (ade *AgentDisconnectedEvent) Type() eventType {
	return AgentDisconnected
}

func (ade *AgentDisconnectedEvent) Data() EventData {
	return &ade.EventData
}

func NewAgentDisconnectedEvent(MAC string) Event {
	return &AgentDisconnectedEvent{
		EventData: AgentConnectedEventData{
			MAC: MAC,
		},
	}
}

type AgentDisconnectedEventData struct {
	MAC string
}

// ConevrtToAgentConnectedEventData implements [EventData].
func (adeData *AgentDisconnectedEventData) ConevrtToAgentConnectedEventData() (AgentConnectedEventData, bool) {
	return AgentConnectedEventData{}, false
}

// ConvertToAgentDisconnectedEventData implements [EventData].
func (adeData *AgentDisconnectedEventData) ConvertToAgentDisconnectedEventData() (AgentDisconnectedEventData, bool) {
	return *adeData, true
}

// ConvertToAgentReceiveFrameEventData implements [EventData].
func (adeData *AgentDisconnectedEventData) ConvertToAgentReceiveFrameEventData() (AgentReceiveFrameEventData, bool) {
	return AgentReceiveFrameEventData{}, false
}

// ConvertToAgentSendFrameEventData implements [EventData].
func (adeData *AgentDisconnectedEventData) ConvertToAgentSendFrameEventData() (AgentSendFrameEventData, bool) {
	return AgentSendFrameEventData{}, false
}
