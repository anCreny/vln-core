package controlsclient

import (
	"fmt"

	"github.com/anCreny/vln-core/internal/contracts/gen/controls"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Controls struct {
	client controls.ControlsServiceClient
	conn   *grpc.ClientConn
}

func NewClient(addr string) (*Controls, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("не удалось создать GRPC клиент: %w", err)
	}

	controlsClient := controls.NewControlsServiceClient(conn)
	return &Controls{
		client: controlsClient,
		conn:   conn,
	}, nil
}

func (c *Controls) Close() {
	c.conn.Close()
}
