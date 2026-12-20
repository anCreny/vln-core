package grpc

import (
	"errors"

	"github.com/anCreny/vln-core/internal/contracts/gen/monitoring"
	"github.com/anCreny/vln-core/internal/process/events"
	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Monitor interface {
	GetCurrentData() events.AgentDataUpdated
}

type MonitoringServiceServer struct {
	monitoring.UnimplementedMonitoringServiceServer

	monitor Monitor
	reg     events.Registrator
}

func NewMonitoringServiceServer(reg events.Registrator, monitor Monitor) *MonitoringServiceServer {
	return &MonitoringServiceServer{
		reg:     reg,
		monitor: monitor,
	}
}

func (m *MonitoringServiceServer) WatchMonitor(req *monitoring.WatchMonitorRequest, stream grpc.ServerStreamingServer[monitoring.MonitorData]) error {
	currentData := m.monitor.GetCurrentData()

	currentDataPB := monitoring.MonitorData{}

	for _, agentData := range currentData.Agents {
		currentDataPB.Agents = append(currentDataPB.Agents, MapAgentData(agentData))
	}

	if err := stream.Send(&currentDataPB); err != nil {
		return err
	}

	readCh, unReg, err := m.reg.RegisterReader()
	if err != nil {
		if errors.Is(err, events.ErrSystemExit) {
			return status.Errorf(
				codes.Unavailable,
				"не удалось подписаться на мониторинг: %v",
				err,
			)
		}
		return status.Errorf(
			codes.Internal,
			"непредвиденная ошибка подписки на мониторинг: %v",
			err,
		)
	}
	defer unReg()

	for {
		select {
		case <-stream.Context().Done():
			return nil
		case data, ok := <-readCh:
			if !ok {
				return nil
			}

			switch payload := data.Payload.(type) {
			case events.AgentDataUpdated:

				var agents []*monitoring.AgentData

				for _, agentData := range payload.Agents {
					agents = append(agents, MapAgentData(agentData))
				}

				if err := stream.Send(&monitoring.MonitorData{
					Agents: agents,
				}); err != nil {
					return err
				}

			}
		}

	}

}

func (m *MonitoringServiceServer) WatchIncomingFrame(req *monitoring.WatchFramesRequest, stream grpc.ServerStreamingServer[monitoring.FrameData]) error {
	reqMAC := [6]byte(req.MAC)

	readCh, unReg, err := m.reg.RegisterReader()
	if err != nil {
		if errors.Is(err, events.ErrSystemExit) {
			return status.Errorf(
				codes.Unavailable,
				"не удалось подписаться на мониторинг: %v",
				err,
			)
		}
		return status.Errorf(
			codes.Internal,
			"непредвиденная ошибка подписки на мониторинг: %v",
			err,
		)
	}
	defer unReg()

	for {
		select {
		case <-stream.Context().Done():
			return nil
		case data, ok := <-readCh:
			if !ok {
				return nil
			}

			if data.MAC != reqMAC {
				continue
			}

			switch payload := data.Payload.(type) {
			case events.AgentIncomeFrame:
				frameData := ParseFrame(gopacket.NewPacket(
					payload.Frame,
					layers.LayerTypeEthernet,
					gopacket.Default,
				))

				if frameData.Err != nil {
					continue
				}

				if err := stream.Send(&monitoring.FrameData{
					Source:      frameData.Source,
					Destination: frameData.Destination,
					Info:        frameData.Info,
					Protocol:    frameData.Protocol,
					Length:      uint32(frameData.Length),
				}); err != nil {
					return err
				}

			case events.AgentDisconnected:
				// если агент отсоединился, закрываем стрим
				return nil
			}
		}

	}

}

func (m *MonitoringServiceServer) WatchOutcomingFrame(req *monitoring.WatchFramesRequest, stream grpc.ServerStreamingServer[monitoring.FrameData]) error {
	reqMAC := [6]byte(req.MAC)

	readCh, unReg, err := m.reg.RegisterReader()
	if err != nil {
		if errors.Is(err, events.ErrSystemExit) {
			return status.Errorf(
				codes.Unavailable,
				"не удалось подписаться на мониторинг: %v",
				err,
			)
		}
		return status.Errorf(
			codes.Internal,
			"непредвиденная ошибка подписки на мониторинг: %v",
			err,
		)
	}
	defer unReg()

	for {
		select {
		case <-stream.Context().Done():
			return nil
		case data, ok := <-readCh:
			if !ok {
				return nil
			}

			if data.MAC != reqMAC {
				continue
			}

			switch payload := data.Payload.(type) {
			case events.AgentOutcomeFrame:
				frameData := ParseFrame(gopacket.NewPacket(
					payload.Frame,
					layers.LayerTypeEthernet,
					gopacket.Default,
				))

				if frameData.Err != nil {
					continue
				}

				if err := stream.Send(&monitoring.FrameData{
					Source:      frameData.Source,
					Destination: frameData.Destination,
					Info:        frameData.Info,
					Protocol:    frameData.Protocol,
					Length:      uint32(frameData.Length),
				}); err != nil {
					return err
				}

			case events.AgentDisconnected:
				// если агент отсоединился, закрываем стрим
				return nil
			}
		}

	}

}
