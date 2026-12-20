package stop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	constant "github.com/anCreny/vln-core/internal/cli/const"
	"github.com/anCreny/vln-core/internal/cli/scope/transient"
	printlong "github.com/anCreny/vln-core/internal/pkg/print"
	"github.com/spf13/cobra"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Command(scope *transient.Scope) *cobra.Command {
	command := &cobra.Command{
		Use:         "stop",
		Annotations: map[string]string{constant.GRPCNeedAnnotationKey: constant.GRPCNeedAnnotationValue},
		Short:       "Stop CORE started in background",
		RunE: func(cmd *cobra.Command, args []string) error {
			err := scope.Client.Shutdown(context.Background())
			if err != nil {
				if status.Code(err) == codes.Unavailable {
					printlong.Println("ЯДРО не запущено")
					return nil
				}

				return fmt.Errorf("ошибка при отправке ЯДРУ команду на остановку: %w", err)
			}

			timeout := time.NewTimer(5 * time.Second)
			touchContext, cancel := context.WithCancel(context.Background())
			defer cancel()
			coreClosed := make(chan struct{})

			go func() {
				for {
					_, err := scope.Client.GetStatus(touchContext)
					if err != nil {
						if status.Code(err) == codes.Unavailable {
							close(coreClosed)
							return
						}

						if errors.Is(err, os.ErrClosed) {
							return
						}

						printlong.Printf("WARNING: неизвестная ошибка при отслеживании жизни ЯДРА: %v\n", err)
						return
					}
				}
			}()

			select {
			case <-timeout.C:
				return errors.New("запрос на остановку отправлен, но не удалось дождаться полной остановки ЯДРА")
			case <-coreClosed:
			}

			printlong.Println("ЯДРО успешно остановлено")

			return nil
		},
	}

	return command
}
