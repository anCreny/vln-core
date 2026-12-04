package events

type eventType string

const (
	AgentConnected    = "agent_connected"     // агент подключился
	AgentDisconnected = "agent_disconnected"  // агент отключился
	AgentReceiveFrame = "agent_receive_frame" // агент получил кадр (core -> agent)
	AgentSendFrame    = "agent_send_frame"    // агент отправил кадр (agent -> core)
)
