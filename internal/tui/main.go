package tui

import (
	"fmt"
	"log/slog"
	"net"
	"os"

	"github.com/anCreny/vln-core/internal/contracts/variables"
	"github.com/anCreny/vln-core/internal/tui/entity"
	monitorclient "github.com/anCreny/vln-core/internal/tui/monitor-client"
	"github.com/anCreny/vln-core/internal/tui/ui"
)

func Run(virtualNetowrk string, debugMode bool, mtu int, agentPort string, logFilePath string, uiLogsPath string) error {
	file, err := os.OpenFile(
		uiLogsPath,
		os.O_CREATE|os.O_WRONLY|os.O_TRUNC,
		0o600,
	)
	if err != nil {
		return fmt.Errorf("ошибка открытия файла логов UI: %w", err)
	}
	defer file.Close()

	handler := slog.NewTextHandler(file, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})

	slog.SetDefault(slog.New(handler))

	monitor, err := monitorclient.NewClient(net.JoinHostPort(variables.GRPCHost, variables.GRPCPort))
	if err != nil {
		return fmt.Errorf("ошибка при подключении к монитору: %w", err)
	}

	coreInfo := entity.CoreInfo{
		VirtualNetwork: virtualNetowrk,
		DebugMode:      debugMode,
		AgentMTU:       mtu,
		AgentLinkPort:  agentPort,
		LogFilePath:    logFilePath,
	}

	ui, err := ui.New(coreInfo, monitor)
	if err != nil {
		return fmt.Errorf("ошибка создания UI: %w", err)
	}

	ui.Render()

	ui.Close()
	monitor.Close()

	return nil

}
