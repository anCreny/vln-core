package show

import (
	"fmt"

	constant "github.com/anCreny/vln-core/internal/cli/const"
	"github.com/anCreny/vln-core/internal/cli/scope/transient"
	"github.com/spf13/cobra"
)

func Command(scope *transient.Scope) *cobra.Command {
	command := &cobra.Command{
		Use: "show",
		Annotations: map[string]string{
			constant.GRPCNeedAnnotationKey: constant.GRPCNeedAnnotationValue,
		},
		Short: "Open CORE monitoring data as UI",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("команда пока не реализована")
			return nil
		},
	}

	return command
}
