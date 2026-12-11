package cmd

import (
	"fmt"

	"github.com/krisharma955/spring-create/internal/ui"
	"github.com/spf13/cobra"
)

func newListDepsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list-deps",
		Short: "List available Spring Boot dependencies from Spring Initializr",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println(ui.Banner())
			fmt.Println(ui.Info("Dependency listing will be available once Spring Initializr integration is complete."))
			return nil
		},
	}
}
