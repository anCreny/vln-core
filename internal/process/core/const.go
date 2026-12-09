package core

import "time"

const (
	SlogAuthor = "core"
)

const (
	TCPReadTimeout  = 1 * time.Minute
	TCPWriteTimeout = 30 * time.Second
	UDPReadTimeout  = 1 * time.Minute
)

const (
	StreamBuffer = 1000
)

const (
	FrameAdditionalSize = 24
)

var (
	EmptyMAC = [6]byte{0, 0, 0, 0, 0, 0}
)
