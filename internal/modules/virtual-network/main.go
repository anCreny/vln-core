package virtualnetwork

import (
	"net/netip"
	"sync"
)

type VirtualNetwork struct {
	Network netip.Prefix

	Subnets map[netip.Addr]struct{}
	mu      sync.Mutex
}

func New() *VirtualNetwork {
	return &VirtualNetwork{
		Network: GenerateNetwork(),
		Subnets: make(map[netip.Addr]struct{}),
	}
}
