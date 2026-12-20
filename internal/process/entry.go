package process

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/anCreny/vln-core/internal/contracts/variables"
	"github.com/anCreny/vln-core/internal/process/controller/grpc"
	"github.com/anCreny/vln-core/internal/process/core"
	"github.com/anCreny/vln-core/internal/process/events"
	linkkey "github.com/anCreny/vln-core/internal/process/modules/link-key"
	virtualnetwork "github.com/anCreny/vln-core/internal/process/modules/virtual-network"
	"github.com/anCreny/vln-core/internal/process/monitoring"
)

const (
	DefaultPort = "9099"
	DefaultMTU  = 1400
)

func Run(port string, mtu int, debug bool) {

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// проверяем порт
	if !isValidPort(port) {
		fmt.Printf("был задан порт неверного формата '%s', будет установлен стандартный порт '%s' \n", port, DefaultPort)
		port = DefaultPort
	}

	// проверяем MTU
	if mtu < 100 {
		fmt.Printf("будет задан стандартный MTU = %d", DefaultMTU)
		mtu = DefaultMTU
	}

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

	// основной принцип работы всего приложения:
	//
	// работает ядро (core), оно принимает подключение агентов и перенаправляет трафик между агентами (основная роль всего процесса).
	//
	// ядро (core) через систему событий (monitoringEventSystem) отправляет события о состоянии агентов - подключение/отправка кадров/прием кадров/отключение.
	//
	// система мониторинга (monitor) читает события из этой системы событий (monitoringEventSystem) и собирает статистику по каждому подключенному агенту.
	//
	// система мониторинга рассылает каждое обновление статистики подключенных агентов всем подписчикам другой системы событий (grpcEventSystem),
	// а так же каждый отправленный/полученный кадр.
	//
	// grpc-сервер (server) принимает подключения через методы grpc-stream, регистрирует на каждый stream чтеца другой системы событий (grpcEventSystem) и рассылает
	// по grpc всем подписчикам необходимые данные: статистика агентов / принятые и отправленные кадры
	// +
	// по grpc-серверу (server) происходит удаленное завершение работы всего процесса и понимание стартовал ли сервис.
	//
	// краткая схема взаимодействия:
	// core -> monitoringEventSystem -> monitor -> grpcEventSystem -> server
	//
	// запускается и останавливается все именно в такой последовательности
	logger.Info("стартуем...")

	if debug {
		level.Set(slog.LevelDebug)
		logger.Info("включен режим отладки")
	}

	logger.Info(fmt.Sprintf("для всех подключаемых агентов будет выставлен mtu = %d", mtu))

	// формируем модули
	virtualNetworkModule := virtualnetwork.New()
	linkKeyModule := linkkey.New()

	logger.Info("сформирована виртуальная сеть", slog.String("network", virtualNetworkModule.Network.String()))

	// создаем систему событий с буфером, чтобы
	// события не ждали рассылки, а скапливались в буфере.
	monitoringEventSystem := events.New(logger, 1000)
	core := core.New(virtualNetworkModule, linkKeyModule, monitoringEventSystem, mtu, logger)

	// создаем события без буфера, чтобы
	// до читателей доходили события только когда
	// читатели есть, без возможных "запоздалых" событий
	grpcEventSystem := events.New(logger, 0)
	monitor := monitoring.NewMonitor(monitoringEventSystem, grpcEventSystem, logger)

	// формирование grpc сервера
	monitoringGRPCPart := grpc.NewMonitoringServiceServer(grpcEventSystem, monitor)
	controlsGRPCPart := grpc.NewControlsServiceServer(virtualNetworkModule.Network, func() {
		logger.Info("пришел запрос на остановку ядра через GRPC")
		cancel()
	})
	server := grpc.NewGRPCServer(monitoringGRPCPart, controlsGRPCPart, logger)

	if err := core.StartListenTCPConnect(port); err != nil {
		logger.Error("произошла ошибка при старте прослушивания TCP подключений", slog.Any("error", err))
		os.Exit(1)
	}
	logger.Info("запущено подключение и обработка агентов")

	if err := monitor.StartCollectData(); err != nil {
		logger.Error("не удалось запустить сбор данных для мониторинга", slog.Any("error", err))
		os.Exit(1)
	}
	logger.Info("запущен сбор мониторинга")

	if err := server.StartListening(net.JoinHostPort("", variables.GRPCPort)); err != nil {
		logger.Error("произошла ошибка при старте GRPC сервера управления", slog.Any("error", err))
		os.Exit(1)
	}
	logger.Info("запущен GRPC сервера управления", slog.String("grpc_port", variables.GRPCPort))

	logger.Info("ядро успешно запущено", slog.String("port", port))

	<-ctx.Done()
	logger.Info("завершаю работу ядра...")

	// останавливаем работу с агентами (прием/перенаправление)
	core.Close()
	logger.Info("прием и обработка новых агентов остановлена")

	// закрываем канал связи core -> monitor
	monitoringEventSystem.Close()

	// останавливаем сбор мониторинга
	monitor.Close()
	logger.Info("сбор мониторинга остановлен")

	// закрываем канал связи monitor -> grpc
	grpcEventSystem.Close()

	shutdownContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	server.Stop(shutdownContext)
	logger.Info("GRPC сервер управления остановлен")

	logger.Info("ядро остановлено")
}
