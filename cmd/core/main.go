package main

import (
	"fmt"
	"os"

	"github.com/anCreny/vln-core/internal/cli/commands"
)

func main() {
	if err := commands.Execute(); err != nil {
		fmt.Printf("error: %v \n", err)
		os.Exit(1)
	}
}
