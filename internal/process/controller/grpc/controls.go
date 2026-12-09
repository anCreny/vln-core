package grpc

import (
	"context"

	"github.com/anCreny/vln-core/internal/contracts/gen/controls"
	"google.golang.org/grpc/status"
)

type ControlsServiceServer struct {
	controls.UnimplementedControlsServiceServer

	shutdown func()
}

func NewControlsServiceServer(shutdown func()) *ControlsServiceServer {
	return &ControlsServiceServer{
		shutdown: shutdown,
	}
}

func (c *ControlsServiceServer) Touch(ctx context.Context, req *controls.TouchRequest) (*controls.TouchResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, status.FromContextError(err).Err()
	}

	return &controls.TouchResponse{}, nil
}

func (c *ControlsServiceServer) Shutdown(ctx context.Context, req *controls.ShutdownRequest) (*controls.ShutdownResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, status.FromContextError(err).Err()
	}

	c.shutdown()

	return &controls.ShutdownResponse{}, nil
}
