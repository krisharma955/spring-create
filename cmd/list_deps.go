package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/krisharma955/spring-create/internal/generator"
	"github.com/krisharma955/spring-create/internal/ui"
	"github.com/spf13/cobra"
)

func newListDepsCmd() *cobra.Command {
	var filter string

	cmd := &cobra.Command{
		Use:   "list-deps",
		Short: "List available Spring Boot dependencies from Spring Initializr",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println(ui.Banner())
			fmt.Println(ui.Info("Fetching dependencies from Spring Initializr..."))

			client := generator.NewClient("", generator.DefaultTimeout)
			meta, err := client.FetchMetadata(context.Background())
			if err != nil {
				return fmt.Errorf("failed to fetch dependencies: %w", err)
			}

			query := strings.ToLower(strings.TrimSpace(filter))
			count := 0
			for _, group := range meta.Dependencies.Values {
				var matched []generator.DependencyItem
				for _, dep := range group.Values {
					if query == "" ||
						strings.Contains(strings.ToLower(dep.ID), query) ||
						strings.Contains(strings.ToLower(dep.Name), query) ||
						strings.Contains(strings.ToLower(dep.Description), query) {
						matched = append(matched, dep)
					}
				}
				if len(matched) == 0 {
					continue
				}

				fmt.Println()
				fmt.Println(ui.SuccessStyle.Render(group.Name))
				for _, dep := range matched {
					count++
					fmt.Printf("  %-24s %s\n", ui.HighlightStyle.Render(dep.ID), ui.SubtitleStyle.Render(dep.Name))
				}
			}

			fmt.Println()
			fmt.Println(ui.Info(fmt.Sprintf("Total dependencies shown: %d", count)))
			return nil
		},
	}

	cmd.Flags().StringVarP(&filter, "filter", "f", "", "Filter dependencies by ID, name, or description")
	return cmd
}
