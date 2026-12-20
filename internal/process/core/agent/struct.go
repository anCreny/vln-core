package agent

import "net"

type LinkAgentRequest struct {
	MAC net.HardwareAddr `json:"mac"`
}

type Instructions struct {
	MTU       int    `json:"mtu"`
	LinkKey   string `json:"link_key"`
	VirtualIP string `json:"virtual_ip"`
	UDPPort   string `json:"udp_port"`
}

type UDPTestDatagram struct {
	LinkKey string `json:"link_key"`
}

type LinkConfirm struct {
	LinkKey string `json:"link_key"`
}
