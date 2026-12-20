package core

import "time"

// slog
const (
	SlogAuthor = "core"
)

// commands
const (
	PingRequestRate = 1 * time.Second
)

var (
	EmptyMAC = [6]byte{0, 0, 0, 0, 0, 0}
)
