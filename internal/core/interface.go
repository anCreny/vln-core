package core

import "net/netip"

type VirtualNetworkModule interface {
	GetSubnet() (netip.Prefix, bool)
	ReleaseSubnet(subnet netip.Prefix)
}

type LinkKeyModule interface {
	Generate() string
}
