package main

import (
	"context"
	"fmt"
	"log/slog"
	"main/internal/config"
	"main/internal/core"
	"main/internal/events"
	linkkey "main/internal/modules/link-key"
	virtualnetwork "main/internal/modules/virtual-network"
	"os"
	"os/signal"
)

func main() {

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	// инициируем логгер
	var level slog.LevelVar
	level.Set(slog.LevelInfo)

	// формируем логгер
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) == 0 &&
				a.Key == slog.TimeKey &&
				a.Value.Kind() == slog.KindTime {
				return slog.String(a.Key, a.Value.Time().Format("15:04:05"))
			}
			return a
		},
		Level: &level,
	}))

	logger.Info("стартуем ядро")

	mtu, port, debug := config.Init()

	if debug {
		level.Set(slog.LevelDebug)
		logger.Info("включен режим отладки")
	}

	logger.Info(fmt.Sprintf("для всех подключаемых агентов будет выставлен mtu = %d", mtu))

	// формируем модули
	virtualNetworkModule := virtualnetwork.New()
	linkKeyModule := linkkey.New()

	logger.Info("сформирована виртуальная сеть", slog.String("network", virtualNetworkModule.Network.String()))

	// создаем систему событий
	eventSystem := events.New(logger)

	// ядро только генерирует события, поэтому ему отправляем только писателя
	coreEventWriter := eventSystem.Writer()

	core := core.New(virtualNetworkModule, linkKeyModule, coreEventWriter, mtu, logger)

	if err := core.ListenTCPConnect(port); err != nil {
		logger.Error("произошла ошибка при старте прослушивания TCP подключений", slog.Any("error", err))
		os.Exit(1)
	}

	logger.Info("ядро запущено", slog.String("port", port))

	<-ctx.Done()

	logger.Info("была получена команда остановки")

	core.Close()

	logger.Info("ядро остановлено")
}
