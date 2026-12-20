package grpc

import (
	"github.com/anCreny/vln-core/internal/contracts/gen/monitoring"
	"github.com/anCreny/vln-core/internal/process/events"
)

func MapAgentData(data events.AgentData) *monitoring.AgentData {
	return &monitoring.AgentData{
		MAC:                      data.MAC[:],
		VirtualIp:                data.VirtualIP,
		TotalIncomingFrames:      data.TotalIncoming,
		TotalOutcomingFrames:     data.TotalOutcoming,
		IncomingFramesPerSecond:  data.IncomingPerSecond,
		OutcomingFramesPerSecond: data.OutcomingPerSecond,
		Ping:                     data.Ping,
	}
}
