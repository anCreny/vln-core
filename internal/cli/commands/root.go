package commands

import (
	"fmt"
	"net"
	"os"
	"path/filepath"

	"github.com/anCreny/vln-core/internal/cli/commands/run"
	"github.com/anCreny/vln-core/internal/cli/commands/show"
	"github.com/anCreny/vln-core/internal/cli/commands/start"
	"github.com/anCreny/vln-core/internal/cli/commands/status"
	"github.com/anCreny/vln-core/internal/cli/commands/stop"
	constant "github.com/anCreny/vln-core/internal/cli/const"
	controlsclient "github.com/anCreny/vln-core/internal/cli/controls-client"
	"github.com/anCreny/vln-core/internal/cli/entity"
	"github.com/anCreny/vln-core/internal/cli/scope/transient"
	"github.com/anCreny/vln-core/internal/contracts/variables"
	"github.com/spf13/cobra"
)

func Execute() error {
	var scope transient.Scope

	root := &cobra.Command{
		Use:               "core [command]",
		DisableAutoGenTag: true,
		SilenceUsage:      true,
		SilenceErrors:     true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Annotations[constant.GRPCNeedAnnotationKey] == constant.GRPCNeedAnnotationValue {

				client, err := controlsclient.NewClient(net.JoinHostPort(variables.GRPCHost, variables.GRPCPort))
				if err != nil {
					return fmt.Errorf("ошибка при создании клиента управления ядра: %w", err)
				}

				scope.Client = client

			}

			if cmd.Annotations[constant.WorkDirAnnotationKey] == constant.WorkDirAnnotationValue {
				homePath, err := os.UserHomeDir()
				if err != nil {
					return fmt.Errorf("ошибка при получении домашней директории пользователя: %w", err)
				}

				workDir := filepath.Join(homePath, entity.WorkDirInHome)

				if err := os.MkdirAll(workDir, 0o700); err != nil {
					return fmt.Errorf("ошибка при создании рабочей директории ядра: %w", err)
				}

				scope.WorkDir = workDir
			}

			return nil
		},
	}

	defer func() {
		if scope.Client != nil {
			scope.Client.Close()
		}
	}()

	root.AddCommand(run.Command(&scope))
	root.AddCommand(start.Command(&scope))
	root.AddCommand(status.Command(&scope))
	root.AddCommand(stop.Command(&scope))
	root.AddCommand(show.Command(&scope))

	return root.Execute()
}
