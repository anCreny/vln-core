package monitorclient

import (
	"fmt"

	"github.com/anCreny/vln-core/internal/contracts/gen/monitoring"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	conn   *grpc.ClientConn
	client monitoring.MonitoringServiceClient
}

func NewClient(addr string) (*Client, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("не удалось создать GRPC клиент: %w", err)
	}

	monitorClient := monitoring.NewMonitoringServiceClient(conn)

	return &Client{
		conn:   conn,
		client: monitorClient,
	}, nil
}

func (c *Client) Close() {
	c.conn.Close()
}
