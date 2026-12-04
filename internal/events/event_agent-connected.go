package events

import "net/netip"

type AgentConnectedEvent struct {
	EventData AgentConnectedEventData
}

func (ace *AgentConnectedEvent) Type() eventType {
	return AgentConnected
}

func (ace *AgentConnectedEvent) Data() EventData {
	return &ace.EventData
}

func NewAgentConnectedEvent(MAC string, ip netip.Prefix) Event {
	return &AgentConnectedEvent{
		EventData: AgentConnectedEventData{
			MAC:     MAC,
			Address: ip,
		},
	}

}

type AgentConnectedEventData struct {
	MAC     string
	Address netip.Prefix
}

func (a *AgentConnectedEventData) ConevrtToAgentConnectedEventData() (AgentConnectedEventData, bool) {
	return *a, true
}

func (a *AgentConnectedEventData) ConvertToAgentDisconnectedEventData() (AgentDisconnectedEventData, bool) {
	return AgentDisconnectedEventData{}, false
}

func (a *AgentConnectedEventData) ConvertToAgentReceiveFrameEventData() (AgentReceiveFrameEventData, bool) {
	return AgentReceiveFrameEventData{}, false
}

func (a *AgentConnectedEventData) ConvertToAgentSendFrameEventData() (AgentSendFrameEventData, bool) {
	return AgentSendFrameEventData{}, false
}
