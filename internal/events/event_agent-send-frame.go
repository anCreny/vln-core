package events

type AgentSendFrameEvent struct {
	EventData AgentSendFrameEventData
}

func (asfe *AgentSendFrameEvent) Type() eventType {
	return AgentSendFrame
}

func (asfe *AgentSendFrameEvent) Data() EventData {
	return &asfe.EventData
}

func NewAgentSendFrameEvent(MAC string) Event {
	return &AgentSendFrameEvent{
		EventData: AgentSendFrameEventData{
			MAC: MAC,
		},
	}
}

type AgentSendFrameEventData struct {
	MAC string
}

func (asfeData *AgentSendFrameEventData) ConevrtToAgentConnectedEventData() (AgentConnectedEventData, bool) {
	return AgentConnectedEventData{}, false
}

func (asfeData *AgentSendFrameEventData) ConvertToAgentDisconnectedEventData() (AgentDisconnectedEventData, bool) {
	return AgentDisconnectedEventData{}, false
}

func (asfeData *AgentSendFrameEventData) ConvertToAgentReceiveFrameEventData() (AgentReceiveFrameEventData, bool) {
	return AgentReceiveFrameEventData{}, false
}

func (asfeData *AgentSendFrameEventData) ConvertToAgentSendFrameEventData() (AgentSendFrameEventData, bool) {
	return *asfeData, true
}
