package controlsclient

import (
	"context"
	"fmt"

	"github.com/anCreny/vln-core/internal/cli/entity"
	"github.com/anCreny/vln-core/internal/contracts/gen/controls"
)

func (c *Controls) Shutdown(ctx context.Context) error {
	_, err := c.client.Shutdown(ctx, &controls.ShutdownRequest{})
	if err != nil {
		return fmt.Errorf("ошибка при запросе остановке ядра: %w", err)
	}

	return nil
}

func (c *Controls) GetStatus(ctx context.Context) (entity.CoreStatus, error) {
	response, err := c.client.GetStatus(ctx, &controls.GetStatusRequest{})
	if err != nil {
		return entity.CoreStatus{}, fmt.Errorf("ошибка при получении статуса ядра: %w", err)
	}

	return entity.CoreStatus{
		VirtualNetwork: response.VirtualNetwork,
	}, nil
}
