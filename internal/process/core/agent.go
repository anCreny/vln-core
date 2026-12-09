package core

import (
	"net"
	"net/netip"
)

type Agent struct {
	UDPConn *net.UDPConn
	Addr    netip.AddrPort
}
