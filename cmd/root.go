package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/krisharma955/spring-create/internal/ui"
	"github.com/spf13/cobra"
)

var (
	Version   = "dev"
	Commit    = "none"
	BuildDate = "unknown"
)

func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "spring-create [project-name]",
		Short: "Generate Spring Boot backend projects from the terminal",
		Long: ui.Banner() + "\n\n" +
			"A fast, interactive CLI tool to generate Spring Boot backend projects\n" +
			"directly from your terminal using Spring Initializr.",
		Version:       Version,
		Args:          cobra.MaximumNArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runCreate(cmd, args)
		},
	}

	rootCmd.SetVersionTemplate(fmt.Sprintf("spring-create %s (commit: %s, built: %s)\n", Version, Commit, BuildDate))
	registerCreateFlags(rootCmd)

	rootCmd.AddCommand(newVersionCmd())
	rootCmd.AddCommand(newListDepsCmd())
	rootCmd.AddCommand(newConfigCmd())

	return rootCmd
}

// Execute runs the root command with signal cancellation and prints styled errors if any occur.
func Execute() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	rootCmd := NewRootCmd()
	if err := rootCmd.ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, ui.Error(err.Error()))
		return err
	}
	return nil
}
