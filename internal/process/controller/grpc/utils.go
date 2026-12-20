package grpc

import (
	"fmt"
	"net"
	"strings"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

type FrameData struct {
	Source      string
	Destination string
	Protocol    string
	Length      int
	Info        string

	Err error
}

func ParseFrame(packet gopacket.Packet) FrameData {
	result := FrameData{
		Length: len(packet.Data()),
	}

	// По умолчанию — адреса канального уровня.
	if link := packet.LinkLayer(); link != nil {
		flow := link.LinkFlow()
		result.Source = flow.Src().String()
		result.Destination = flow.Dst().String()
	}

	// Если есть сетевой уровень — используем IP-адреса.
	if network := packet.NetworkLayer(); network != nil {
		flow := network.NetworkFlow()
		result.Source = flow.Src().String()
		result.Destination = flow.Dst().String()
	}

	decoded := packet.Layers()

	for i := len(decoded) - 1; i >= 0; i-- {
		layer := decoded[i]
		layerType := layer.LayerType()

		// Эти слои не являются названием протокола.
		if layerType == gopacket.LayerTypePayload ||
			layerType == gopacket.LayerTypeDecodeFailure {
			continue
		}

		// Последний разобранный протокол.
		if result.Protocol == "" {
			result.Protocol = layerType.String()
		}

		// Первый поддерживаемый маппер сверху вниз.
		if result.Info == "" {
			result.Info = MapInfo(layer)
		}

		if result.Protocol != "" && result.Info != "" {
			break
		}
	}

	if result.Protocol == "" {
		result.Protocol = "Unknown"
	}

	if failure := packet.ErrorLayer(); failure != nil {
		result.Err = failure.Error()
	}

	return result
}

func MapInfo(layer gopacket.Layer) string {
	switch p := layer.(type) {
	case *layers.TCP:
		return fmt.Sprintf(
			"%d → %d [%s] Seq=%d Ack=%d Win=%d Len=%d",
			p.SrcPort, p.DstPort,
			tcpFlags(p),
			p.Seq, p.Ack, p.Window,
			len(p.Payload),
		)

	case *layers.UDP:
		return fmt.Sprintf(
			"%d → %d Len=%d",
			p.SrcPort, p.DstPort, len(p.Payload),
		)

	case *layers.DNS:
		direction := "Query"
		if p.QR {
			direction = "Response"
		}

		info := fmt.Sprintf("%s ID=0x%04x", direction, p.ID)

		if len(p.Questions) > 0 {
			q := p.Questions[0]
			info += fmt.Sprintf(" %s %q", q.Type, string(q.Name))
		}

		if p.QR {
			info += fmt.Sprintf(
				" %s Answers=%d",
				p.ResponseCode, len(p.Answers),
			)
		}

		return info

	case *layers.DHCPv4:
		message := p.Operation.String()

		for _, option := range p.Options {
			if option.Type == layers.DHCPOptMessageType &&
				len(option.Data) == 1 {
				message = layers.DHCPMsgType(option.Data[0]).String()
				break
			}
		}

		return fmt.Sprintf("%s XID=0x%08x", message, p.Xid)

	case *layers.DHCPv6:
		return fmt.Sprintf(
			"%s XID=0x%x",
			p.MsgType, p.TransactionID,
		)

	case *layers.ARP:
		return fmt.Sprintf(
			"Operation=%d %s → %s",
			p.Operation,
			net.IP(p.SourceProtAddress),
			net.IP(p.DstProtAddress),
		)

	case *layers.ICMPv4:
		return fmt.Sprintf(
			"%s ID=%d Seq=%d",
			p.TypeCode, p.Id, p.Seq,
		)

	case *layers.ICMPv6:
		return p.TypeCode.String()

	default:
		return ""
	}
}

func tcpFlags(p *layers.TCP) string {
	var flags []string

	for _, flag := range []struct {
		enabled bool
		name    string
	}{
		{p.SYN, "SYN"},
		{p.ACK, "ACK"},
		{p.FIN, "FIN"},
		{p.RST, "RST"},
		{p.PSH, "PSH"},
		{p.URG, "URG"},
		{p.ECE, "ECE"},
		{p.CWR, "CWR"},
		{p.NS, "NS"},
	} {
		if flag.enabled {
			flags = append(flags, flag.name)
		}
	}

	return strings.Join(flags, ", ")
}
