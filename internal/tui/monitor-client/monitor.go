package monitorclient

import (
	"context"
	"fmt"
	"net"

	"github.com/anCreny/vln-core/internal/contracts/gen/monitoring"
	"github.com/anCreny/vln-core/internal/tui/entity"
)

func (c *Client) WatchMonitor(ctx context.Context) (<-chan entity.MonitorData, error) {
	stream, err := c.client.WatchMonitor(ctx, &monitoring.WatchMonitorRequest{})
	if err != nil {
		return nil, fmt.Errorf("ошибка при получении стрима мониторинга ядра: %w", mapError(err))
	}
	defer stream.CloseSend()

	streamCh := make(chan entity.MonitorData)

	go func() {
		defer close(streamCh)

		for {
			data, err := stream.Recv()
			if err != nil {
				return
			}

			select {
			case streamCh <- monitorDataToEntity(data):
			case <-ctx.Done():
				return
			}
		}
	}()

	return streamCh, nil
}

func (c *Client) WatchAgentIncomingFrames(ctx context.Context, agentMAC [6]byte) (<-chan entity.FrameData, error) {
	stream, err := c.client.WatchIncomingFrame(ctx, &monitoring.WatchFramesRequest{
		MAC: []byte(net.HardwareAddr(agentMAC[:])),
	})
	if err != nil {
		return nil, fmt.Errorf("ошибка при получении стрима приходящих кадров от агента: %w", mapError(err))
	}
	defer stream.CloseSend()

	streamCh := make(chan entity.FrameData)

	go func() {
		defer close(streamCh)

		for {
			data, err := stream.Recv()
			if err != nil {
				return
			}

			select {
			case streamCh <- frameDataToEntity(data):
			case <-ctx.Done():
				return
			}
		}
	}()

	return streamCh, nil
}

func (c *Client) WatchAgentOutcomingFrames(ctx context.Context, agentMAC [6]byte) (<-chan entity.FrameData, error) {
	stream, err := c.client.WatchOutcomingFrame(ctx, &monitoring.WatchFramesRequest{
		MAC: []byte(net.HardwareAddr(agentMAC[:])),
	})
	if err != nil {
		return nil, fmt.Errorf("ошибка при получении стрима приходящих кадров от агента: %w", mapError(err))
	}
	defer stream.CloseSend()

	streamCh := make(chan entity.FrameData)

	go func() {
		defer close(streamCh)

		for {
			data, err := stream.Recv()
			if err != nil {
				return
			}

			select {
			case streamCh <- frameDataToEntity(data):
			case <-ctx.Done():
				return
			}
		}
	}()

	return streamCh, nil
}
