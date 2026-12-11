package cmd

import (
	"fmt"

	"github.com/krisharma955/spring-create/internal/ui"
	"github.com/spf13/cobra"
)

func registerCreateFlags(cmd *cobra.Command) {
	// Flags will be wired in Phase 5.
}

func runCreate(cmd *cobra.Command, args []string) error {
	fmt.Println(ui.Banner())
	if len(args) > 0 {
		fmt.Println(ui.Info(fmt.Sprintf("Project name: %s", args[0])))
	}
	fmt.Println(ui.Info("Run `spring-create --help` to see available commands and options."))
	return nil
}
