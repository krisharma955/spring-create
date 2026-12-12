package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/krisharma955/spring-create/internal/archive"
	"github.com/krisharma955/spring-create/internal/config"
	"github.com/krisharma955/spring-create/internal/downloader"
	"github.com/krisharma955/spring-create/internal/generator"
	"github.com/krisharma955/spring-create/internal/prompt"
	"github.com/krisharma955/spring-create/internal/ui"
	"github.com/krisharma955/spring-create/internal/validator"
	"github.com/spf13/cobra"
)

type createOptions struct {
	name         string
	group        string
	artifact     string
	pkg          string
	build        string
	language     string
	java         string
	boot         string
	configFormat string
	deps         []string
	dir          string
	quick        bool
	force        bool
	apiURL       string
}

var opts createOptions

func registerCreateFlags(cmd *cobra.Command) {
	opts = createOptions{}
	f := cmd.Flags()
	f.StringVar(&opts.name, "name", "", "Project name")
	f.StringVar(&opts.group, "group", "", "Group ID (e.g., com.example)")
	f.StringVar(&opts.artifact, "artifact", "", "Artifact ID")
	f.StringVar(&opts.pkg, "package", "", "Base Java package name")
	f.StringVar(&opts.build, "build", "", "Build tool (maven, gradle, gradle-kotlin)")
	f.StringVar(&opts.language, "language", "", "Programming language (java, kotlin, groovy)")
	f.StringVar(&opts.java, "java", "", "Java version (e.g., 21, 17)")
	f.StringVar(&opts.boot, "boot", "", "Spring Boot version")
	f.StringVar(&opts.configFormat, "config-format", "", "Spring configuration file format (properties, yaml)")
	f.StringSliceVar(&opts.deps, "deps", nil, "Comma-separated dependency IDs (e.g., web,data-jpa,postgresql)")
	f.StringVar(&opts.dir, "dir", "", "Output directory")
	f.BoolVar(&opts.quick, "quick", false, "Skip interactive prompts and use flags/defaults")
	f.BoolVar(&opts.force, "force", false, "Allow overwriting an existing non-empty directory")
	f.StringVar(&opts.apiURL, "api-url", "", "Spring Initializr API base URL")
	_ = f.MarkHidden("api-url")
}

func runCreate(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}

	userCfg, err := config.Load("")
	if err != nil {
		return err
	}

	fmt.Println(ui.Banner())
	fmt.Println(ui.Info("Fetching Spring Initializr metadata..."))

	client := generator.NewClient(opts.apiURL, generator.DefaultTimeout)
	meta, err := client.FetchMetadata(ctx)
	if err != nil {
		return fmt.Errorf("failed to contact Spring Initializr: %w", err)
	}

	cfg := buildInitialConfig(cmd, args, meta)
	config.ApplyToProjectConfig(userCfg, cfg)

	if !opts.quick {
		cfg, err = prompt.RunInteractive(cfg, meta)
		if err != nil {
			if errors.Is(err, prompt.ErrCancelled) {
				fmt.Println(ui.Warn("Project creation cancelled."))
				return nil
			}
			return err
		}
	} else {
		applyQuickDefaults(cfg, meta)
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
	if strings.Contains(cfg.BuildTool, "gradle") {
		fmt.Println("  ./gradlew bootRun")
	} else {
		fmt.Println("  ./mvnw spring-boot:run")
	}
	return nil
}

func buildInitialConfig(cmd *cobra.Command, args []string, meta *generator.Metadata) *generator.ProjectConfig {
	cfg := &generator.ProjectConfig{
		Force: opts.force,
	}

	// Positional arg sets project name if --name wasn't explicitly passed
	if len(args) > 0 && !cmd.Flags().Changed("name") {
		cfg.Name = args[0]
	}
	if cmd.Flags().Changed("name") {
		cfg.Name = opts.name
	}
	if cmd.Flags().Changed("group") {
		cfg.GroupID = opts.group
	}
	if cmd.Flags().Changed("artifact") {
		cfg.ArtifactID = opts.artifact
	}
	if cmd.Flags().Changed("package") {
		cfg.PackageName = opts.pkg
	}
	if cmd.Flags().Changed("build") {
		cfg.BuildTool = opts.build
	}
	if cmd.Flags().Changed("language") {
		cfg.Language = opts.language
	}
	if cmd.Flags().Changed("java") {
		cfg.JavaVersion = opts.java
	}
	if cmd.Flags().Changed("boot") {
		cfg.BootVersion = opts.boot
	}
	if cmd.Flags().Changed("config-format") {
		cfg.ConfigurationFileFormat = opts.configFormat
	}
	if cmd.Flags().Changed("deps") {
		cfg.Dependencies = cleanDeps(opts.deps)
	}
	if cmd.Flags().Changed("dir") {
		cfg.OutputDir = opts.dir
	}

	return cfg
}

func applyQuickDefaults(cfg *generator.ProjectConfig, meta *generator.Metadata) {
	if cfg.Name == "" {
		if meta.Name.Default != "" {
			cfg.Name = meta.Name.Default
		} else {
			cfg.Name = "demo"
		}
	}
	if cfg.GroupID == "" {
		if meta.GroupID.Default != "" {
			cfg.GroupID = meta.GroupID.Default
		} else {
			cfg.GroupID = "com.example"
		}
	}
	if cfg.ArtifactID == "" {
		cfg.ArtifactID = validator.SanitizeArtifactID(cfg.Name)
	}
	if cfg.PackageName == "" {
		cfg.PackageName = validator.DefaultPackageName(cfg.GroupID, cfg.ArtifactID)
	}
	if cfg.BuildTool == "" {
		cfg.BuildTool = meta.Type.Default
	}
	if cfg.Language == "" {
		cfg.Language = meta.Language.Default
	}
	if cfg.JavaVersion == "" {
		cfg.JavaVersion = meta.JavaVersion.Default
	}
	if cfg.BootVersion == "" {
		cfg.BootVersion = meta.BootVersion.Default
	}
	if cfg.Packaging == "" {
		cfg.Packaging = meta.Packaging.Default
	}
	if cfg.ConfigurationFileFormat == "" {
		cfg.ConfigurationFileFormat = meta.ConfigurationFileFormat.Default
	}
	if cfg.OutputDir == "" {
		cfg.OutputDir = "./" + cfg.ArtifactID
	}
}

func cleanDeps(raw []string) []string {
	var out []string
	seen := make(map[string]bool)
	for _, d := range raw {
		d = strings.TrimSpace(d)
		if d != "" && !seen[d] {
			seen[d] = true
			out = append(out, d)
		}
	}
	return out
}
