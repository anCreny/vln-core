package run

import (
	"fmt"
	"path/filepath"

	constant "github.com/anCreny/vln-core/internal/cli/const"
	"github.com/anCreny/vln-core/internal/cli/scope/transient"
	"github.com/anCreny/vln-core/internal/process"
	"github.com/gofrs/flock"
	"github.com/spf13/cobra"
)

func Command(scope *transient.Scope) *cobra.Command {
	command := &cobra.Command{
		Use:         "run",
		Short:       "Starts CORE in hand",
		Annotations: map[string]string{constant.WorkDirAnnotationKey: constant.WorkDirAnnotationValue},
		RunE: func(cmd *cobra.Command, args []string) error {
			// блокировка процесса работы ядра
			// через блокировку файла core.lock
			lockFilePath := filepath.Join(scope.WorkDir, "core.lock")
			processLock := flock.New(lockFilePath)

			locked, err := processLock.TryLock()
			if err != nil {
				return fmt.Errorf("ошибка при попытке взять блокировку процесса: %w", err)
			}

			if !locked {
				return fmt.Errorf("ядро уже запущено: core.lock занят")
			}

			defer processLock.Close()

			port, _ := cmd.Flags().GetString("port")
			mtu, _ := cmd.Flags().GetInt("mtu")
			debug, _ := cmd.Flags().GetBool("debug")

			process.Run(port, mtu, debug)

			return nil
		},
	}

	command.Flags().String("port", "9099", "TCP port to get agent connections")
	command.Flags().Int("mtu", 1400, "MTU to agents to set as instruction")
	command.Flags().Bool("debug", false, "Allow debug logs output")

	return command
}
