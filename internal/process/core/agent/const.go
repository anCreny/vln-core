package agent

import "time"

const (
	TCPReadTimeout  = 1 * time.Minute
	TCPWriteTimeout = 30 * time.Second
	UDPReadTimeout  = 1 * time.Minute
)

const (
	FrameAdditionalSize = 24
)

const (
	StreamBufferCapacity = 1000
)
