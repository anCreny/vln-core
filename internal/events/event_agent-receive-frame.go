package events

type AgentReceiveFrameEvent struct {
	EventData AgentReceiveFrameEventData
}

func (arfe *AgentReceiveFrameEvent) Type() eventType {
	return AgentReceiveFrame
}

func (arfe *AgentReceiveFrameEvent) Data() EventData {
	return &arfe.EventData
}

func NewAgentReceiveFrameEvent(MAC string) Event {
	return &AgentReceiveFrameEvent{
		EventData: AgentReceiveFrameEventData{
			MAC: MAC,
		},
	}
}

type AgentReceiveFrameEventData struct {
	MAC string
}

func (arfeData *AgentReceiveFrameEventData) ConevrtToAgentConnectedEventData() (AgentConnectedEventData, bool) {
	return AgentConnectedEventData{}, false
}

func (arfeData *AgentReceiveFrameEventData) ConvertToAgentDisconnectedEventData() (AgentDisconnectedEventData, bool) {
	return AgentDisconnectedEventData{}, false
}

func (arfeData *AgentReceiveFrameEventData) ConvertToAgentReceiveFrameEventData() (AgentReceiveFrameEventData, bool) {
	return *arfeData, true
}

func (a *AgentReceiveFrameEventData) ConvertToAgentSendFrameEventData() (AgentSendFrameEventData, bool) {
	return AgentSendFrameEventData{}, false
}
