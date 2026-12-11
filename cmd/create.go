package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/krisharma955/spring-create/internal/archive"
	"github.com/krisharma955/spring-create/internal/downloader"
	"github.com/krisharma955/spring-create/internal/generator"
	"github.com/krisharma955/spring-create/internal/prompt"
	"github.com/krisharma955/spring-create/internal/ui"
	"github.com/krisharma955/spring-create/internal/validator"
	"github.com/spf13/cobra"
)

func registerCreateFlags(cmd *cobra.Command) {
	// Flags will be wired in Phase 5.
}

func runCreate(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}

	fmt.Println(ui.Banner())
	fmt.Println(ui.Info("Fetching Spring Initializr metadata..."))

	client := generator.NewClient("", generator.DefaultTimeout)
	meta, err := client.FetchMetadata(ctx)
	if err != nil {
		return fmt.Errorf("failed to contact Spring Initializr: %w", err)
	}

	cfg := &generator.ProjectConfig{}
	if len(args) > 0 {
		cfg.Name = args[0]
	}

	cfg, err = prompt.RunInteractive(cfg, meta)
	if err != nil {
		if errors.Is(err, prompt.ErrCancelled) {
			fmt.Println(ui.Warn("Project creation cancelled."))
			return nil
		}
		return err
	}

	if err := validator.ValidateConfig(cfg, meta); err != nil {
		return err
	}

	fmt.Println(ui.Info("Generating and downloading project..."))
	zipPath, err := downloader.DownloadProject(ctx, client, cfg)
	if err != nil {
		return err
	}
	defer os.Remove(zipPath)

	fmt.Println(ui.Info(fmt.Sprintf("Extracting project to %s...", cfg.OutputDir)))
	if err := archive.ExtractZip(zipPath, cfg.OutputDir, cfg.Force); err != nil {
		return err
	}

	fmt.Println()
	fmt.Println(ui.Success(fmt.Sprintf("Project %q created successfully at %s", cfg.Name, cfg.OutputDir)))
	fmt.Println()
	fmt.Println("Next steps:")
	fmt.Printf("  cd %s\n", cfg.OutputDir)
	if cfg.BuildTool == "gradle-project" || cfg.BuildTool == "gradle-project-kotlin" {
		fmt.Println("  ./gradlew bootRun")
	} else {
		fmt.Println("  ./mvnw spring-boot:run")
	}
	return nil
}
