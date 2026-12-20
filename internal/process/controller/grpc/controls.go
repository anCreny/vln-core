package grpc

import (
	"context"
	"net/netip"

	"github.com/anCreny/vln-core/internal/contracts/gen/controls"
	"google.golang.org/grpc/status"
)

type ControlsServiceServer struct {
	controls.UnimplementedControlsServiceServer

	virtualNetwork netip.Prefix
	shutdown       func()
}

func NewControlsServiceServer(virtualNetwork netip.Prefix, shutdown func()) *ControlsServiceServer {
	return &ControlsServiceServer{
		virtualNetwork: virtualNetwork,
		shutdown:       shutdown,
	}
}

func (c *ControlsServiceServer) GetStatus(ctx context.Context, req *controls.GetStatusRequest) (*controls.GetStatusResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, status.FromContextError(err).Err()
	}

	return &controls.GetStatusResponse{
		VirtualNetwork: c.virtualNetwork.String(),
	}, nil
}

func (c *ControlsServiceServer) Shutdown(ctx context.Context, req *controls.ShutdownRequest) (*controls.ShutdownResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, status.FromContextError(err).Err()
	}

	c.shutdown()

	return &controls.ShutdownResponse{}, nil
}
