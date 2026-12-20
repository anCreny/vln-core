package start

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	constant "github.com/anCreny/vln-core/internal/cli/const"
	"github.com/anCreny/vln-core/internal/cli/entity"
	"github.com/anCreny/vln-core/internal/cli/scope/transient"
	printlong "github.com/anCreny/vln-core/internal/pkg/print"
	"github.com/gofrs/flock"
	"github.com/spf13/cobra"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Command(scope *transient.Scope) *cobra.Command {
	command := &cobra.Command{
		Use:   "start",
		Short: "Start CORE in background",
		Annotations: map[string]string{
			constant.GRPCNeedAnnotationKey: constant.GRPCNeedAnnotationValue,
			constant.WorkDirAnnotationKey:  constant.WorkDirAnnotationValue,
		},
		RunE: func(cmd *cobra.Command, args []string) error {

			// своебразный mutex запуска ядра
			startLock := flock.New(filepath.Join(scope.WorkDir, "start.lock"))

			locked, lockErr := startLock.TryLock()
			if lockErr != nil {
				return fmt.Errorf("ошибка взятия блокировки запуска ЯДРА: %w", lockErr)
			}

			if !locked {
				return fmt.Errorf("процесс запуска уже идет")
			}

			defer startLock.Close()

			// проверим не запущен ли сервер
			_, err := scope.Client.GetStatus(context.Background())
			if err != nil {
				if status.Code(err) != codes.Unavailable {
					return fmt.Errorf("ошибка проверки жизни ЯДРА: %w", err)
				}
			}

			if err == nil {
				printlong.Println("ЯДРО уже запущено")
				return nil
			}

			// получаем путь до текущего исполняемого файла
			executablePath, err := os.Executable()
			if err != nil {
				return fmt.Errorf("произошла ошибка при определении пути до бинарника: %w", err)
			}

			childPort, _ := cmd.Flags().GetString("port")
			childMTU, _ := cmd.Flags().GetInt("mtu")
			childDebug, _ := cmd.Flags().GetBool("debug")

			childArgs := append(
				[]string{"run"},
				fmt.Sprintf("--port=%s", childPort),
				fmt.Sprintf("--mtu=%d", childMTU),
				fmt.Sprintf("--debug=%t", childDebug),
			)

			child := exec.Command(executablePath, childArgs...)

			child.SysProcAttr = &syscall.SysProcAttr{
				Setsid: true,
			}

			// Без чтения из терминала.
			child.Stdin = nil

			// Для вывода логов откроем файл и укажем его для вывода процесса.
			logFilePath, _ := cmd.Flags().GetString("log-path")

			if strings.EqualFold(logFilePath, entity.LogsDefaultFileName) {
				logFilePath = filepath.Join(scope.WorkDir, logFilePath)
			}

			logFile, err := os.CreateTemp(scope.WorkDir, "*-core.logs")
			if err != nil {
				return fmt.Errorf("произошла ошибка открытия файла для вывода логов: %w", err)
			}

			child.Stdout = logFile
			child.Stderr = logFile

			if err := child.Start(); err != nil {
				return fmt.Errorf("ошибка старта процесса для ЯДРА: %w", err)
			}

			timeout := time.NewTimer(5 * time.Second)
			coreStarted := make(chan struct{})
			touchContext, cancel := context.WithCancel(context.Background())
			defer cancel()

			var coreStatus entity.CoreStatus

			go func() {
				for {
					st, err := scope.Client.GetStatus(touchContext)
					if err == nil {
						coreStatus = st
						close(coreStarted)
						return
					}
				}
			}()

			select {
			case <-timeout.C:
				return fmt.Errorf("не удалось дождаться запуска ЯДРА")
			case <-coreStarted:
			}

			finalLogFilePath := logFilePath

			// "создаем" файл для логов (там уже логи старта)
			if err := os.Rename(logFile.Name(), logFilePath); err != nil {
				printlong.Printf("WARNING: проблема с созданием лог файла: %v\n", err)
				finalLogFilePath = logFile.Name()
			}

			// создаем файл с конфигурацией
			configFile, err := os.OpenFile(filepath.Join(scope.WorkDir, "core.json"), os.O_CREATE|os.O_TRUNC|os.O_RDWR, 0o700)
			if err != nil {
				printlong.Printf("WARNING: проблема открытия файла для записи конфигурации: %v\n", err)
				printlong.Println("ЯДРО запущено")
				return nil
			}

			config := entity.Config{
				TCPPort:        childPort,
				LogFilePath:    finalLogFilePath,
				Debug:          childDebug,
				MTU:            childMTU,
				VirtualNetwork: coreStatus.VirtualNetwork,
			}

			if err := json.NewEncoder(configFile).Encode(config); err != nil {
				printlong.Printf("WARNING: проблема записи конфигурации в файл: %v", err)
			}

			printlong.Println("ЯДРО запущено")
			return nil
		},
	}

	command.Flags().String("port", "9099", "TCP port to get agent connections")
	command.Flags().Int("mtu", 1400, "MTU to agents to set as instruction")
	command.Flags().Bool("debug", false, "Allow debug logs output")
	command.Flags().String("log-path", entity.LogsDefaultFileName, "File to write CORE logs")

	return command
}
