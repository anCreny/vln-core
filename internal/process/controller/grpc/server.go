package grpc

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"

	"github.com/anCreny/vln-core/internal/contracts/gen/controls"
	"github.com/anCreny/vln-core/internal/contracts/gen/monitoring"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type Server struct {
	grpcServer *grpc.Server
	logger     *slog.Logger
}

func NewGRPCServer(monitoringServiceServer *MonitoringServiceServer, controlsServiceServer *ControlsServiceServer, logger *slog.Logger) *Server {
	server := grpc.NewServer()

	reflection.Register(server)
	monitoring.RegisterMonitoringServiceServer(server, monitoringServiceServer)
	controls.RegisterControlsServiceServer(server, controlsServiceServer)

	return &Server{
		grpcServer: server,
		logger:     logger.With("system", "grpc-server"),
	}
}

func (s *Server) StartListening(addr string) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("ошибка во время начала прослушивания TCP соединения для GRPC сервера: %w", err)
	}

	go func() {
		err = s.grpcServer.Serve(listener)

		if errors.Is(err, grpc.ErrServerStopped) {
			return
		}

		if err != nil {
			// Закрываем оставшиеся соединения при ошибке listener.
			s.grpcServer.Stop()
			s.logger.Warn("сервера остановлен по ошибке", slog.Any("error", err))
		}
	}()

	return nil
}

func (s *Server) Stop(ctx context.Context) {
	stopped := make(chan struct{})

	go func() {
		s.grpcServer.GracefulStop()
		close(stopped)
	}()

	select {
	case <-stopped:
		return

	case <-ctx.Done():
		s.grpcServer.Stop()
		s.logger.Warn("сервера остановлен принудительно")
	}
}
