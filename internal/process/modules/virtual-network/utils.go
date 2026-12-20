package virtualnetwork

import (
	"math/rand"
	"net/netip"
)

func GenerateNetwork() netip.Prefix {
	addr := netip.AddrFrom4([4]byte{
		10,
		byte(rand.Intn(256)),
		byte(rand.Intn(256)),
		0,
	})

	return netip.PrefixFrom(addr, 24)
}
