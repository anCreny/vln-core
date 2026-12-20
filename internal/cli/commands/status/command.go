package status

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	constant "github.com/anCreny/vln-core/internal/cli/const"
	"github.com/anCreny/vln-core/internal/cli/entity"
	"github.com/anCreny/vln-core/internal/cli/scope/transient"
	printlong "github.com/anCreny/vln-core/internal/pkg/print"
	"github.com/spf13/cobra"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Command(scope *transient.Scope) *cobra.Command {
	command := &cobra.Command{
		Use:   "status",
		Short: "Check CORE status",
		Annotations: map[string]string{
			constant.GRPCNeedAnnotationKey: constant.GRPCNeedAnnotationValue,
			constant.WorkDirAnnotationKey:  constant.WorkDirAnnotationValue,
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := scope.Client.GetStatus(context.Background())
			if err != nil {
				if status.Code(err) == codes.Unavailable {
					printlong.Println("Status: not started")
					return nil
				}

				return fmt.Errorf("ошибка проверки жизни ядра: %w", err)
			}

			printlong.Println("Status: OK")
			fmt.Println("----------")

			configFile, err := os.OpenFile(filepath.Join(scope.WorkDir, entity.ConfigFileName), os.O_RDONLY, 0o600)
			if err != nil {
				fmt.Printf("ошибка открытия файла конфигурации запущенного ЯДРА: %v\n", err)
				return nil
			}

			var config entity.Config

			if err := json.NewDecoder(configFile).Decode(&config); err != nil {
				fmt.Printf("ошибка получения данных из файла конфигурации запущенного ЯДРА: %v\n", err)
				return nil
			}

			fmt.Printf("Agent link port\t: \t%s \nDebug mode\t: \t%t \nAgent MTU\t: \t%d \nLogfile path\t: \t%s\nVirtual network\t: \t%s\n", config.TCPPort, config.Debug, config.MTU, config.LogFilePath, config.VirtualNetwork)

			return nil
		},
	}

	return command
}
