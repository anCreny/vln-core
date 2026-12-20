package message

import "net/netip"

type MonitorData struct {
	ConnectedAgents []AgentData
}

type AgentData struct {
	MAC          [6]byte
	VirtualIP    netip.Addr
	TotalIn      int64
	InPerSecond  int32
	TotalOut     int64
	OutPerSecond int32
	Ping         int32
}
