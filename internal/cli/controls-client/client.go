package controlsclient

import (
	"context"
	"fmt"

	"github.com/anCreny/vln-core/internal/contracts/gen/controls"
)

func (c *Controls) Shutdown(ctx context.Context) error {
	_, err := c.client.Shutdown(ctx, &controls.ShutdownRequest{})
	if err != nil {
		return fmt.Errorf("ошибка при запросе остановке ядра: %w", err)
	}

	return nil
}

func (c *Controls) Touch(ctx context.Context) error {
	_, err := c.client.Touch(ctx, &controls.TouchRequest{})
	if err != nil {
		return fmt.Errorf("ошибка при прикосновении к ядру: %w", err)
	}

	return nil
}
