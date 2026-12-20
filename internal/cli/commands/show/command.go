package show

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"

	constant "github.com/anCreny/vln-core/internal/cli/const"
	"github.com/anCreny/vln-core/internal/cli/entity"
	"github.com/anCreny/vln-core/internal/cli/scope/transient"
	printlong "github.com/anCreny/vln-core/internal/pkg/print"
	"github.com/anCreny/vln-core/internal/tui"
	"github.com/spf13/cobra"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Command(scope *transient.Scope) *cobra.Command {
	command := &cobra.Command{
		Use: "show",
		Annotations: map[string]string{
			constant.GRPCNeedAnnotationKey: constant.GRPCNeedAnnotationValue,
			constant.WorkDirAnnotationKey:  constant.WorkDirAnnotationValue,
		},
		Short: "Open CORE monitoring data in TUI",
		RunE: func(cmd *cobra.Command, args []string) error {
			// проверяем существует ли сервер
			_, err := scope.Client.GetStatus(cmd.Context())
			if err != nil {
				if status.Code(err) == codes.Unavailable {
					printlong.Println("ЯДРО не запущено")
					return nil
				}

				printlong.Printf("произошла ошибка при попытке коснуться ЯДРА: %v\n", err)
				return nil
			}

			// открываем файл конфигурации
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

			if err := tui.Run(
				config.VirtualNetwork,
				config.Debug,
				config.MTU,
				config.TCPPort,
				config.LogFilePath,
				path.Join(scope.WorkDir, entity.UILogFileName),
			); err != nil {
				printlong.Printf("произошла ошибка при старте TUI: %v\n", err)
			}

			return nil
		},
	}

	return command
}
