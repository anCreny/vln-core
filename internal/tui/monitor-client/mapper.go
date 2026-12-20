package monitorclient

import (
	"errors"
	"fmt"
	"net/netip"

	"github.com/anCreny/vln-core/internal/contracts/gen/monitoring"
	"github.com/anCreny/vln-core/internal/tui/entity"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func mapError(err error) error {
	if err == nil {
		return nil
	}

	switch status.Code(err) {
	case codes.Unavailable:
		return errors.New("не удалось подключиться к ядру")

	case codes.DeadlineExceeded:
		return errors.New("превышено время ожидания открытия стрима")

	case codes.Canceled:
		return errors.New("открытие стрима отменено")

	case codes.InvalidArgument:
		return errors.New("переданы некорректные параметры подписки")

	case codes.NotFound:
		return errors.New("запрошенный ресурс не найден")

	case codes.Unimplemented:
		return errors.New("ядро не поддерживает запрошенный стрим")

	default:
		return fmt.Errorf("не удалось открыть стрим: %w", err)
	}
}

func monitorDataToEntity(data *monitoring.MonitorData) entity.MonitorData {
	res := entity.MonitorData{}

	if data == nil {
		return res
	}

	for _, agentData := range data.Agents {
		virtualIP, _ := netip.ParseAddr(agentData.VirtualIp)
		res.ConnectedAgents = append(res.ConnectedAgents, entity.AgentData{
			MAC:          [6]byte(agentData.MAC),
			VirtualIP:    virtualIP,
			TotalIn:      agentData.TotalIncomingFrames,
			TotalOut:     agentData.TotalOutcomingFrames,
			InPerSecond:  agentData.IncomingFramesPerSecond,
			OutPerSecond: agentData.OutcomingFramesPerSecond,
			Ping:         agentData.Ping,
		})
	}

	return res
}

func frameDataToEntity(data *monitoring.FrameData) entity.FrameData {
	return entity.FrameData{
		Source:      data.Source,
		Destination: data.Destination,
		Info:        data.Info,
		Protocol:    data.Protocol,
		Length:      data.Length,
	}
}
