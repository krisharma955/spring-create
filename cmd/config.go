package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/krisharma955/spring-create/internal/config"
	"github.com/krisharma955/spring-create/internal/ui"
	"github.com/spf13/cobra"
)

func newConfigCmd() *cobra.Command {
	configCmd := &cobra.Command{
		Use:   "config",
		Short: "Manage saved project configuration defaults",
		Long:  "View, initialize, update, or reset user configuration stored in ~/.spring-create/config.yaml.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := config.DefaultPath()
			if err != nil {
				return err
			}
			cfg, err := config.Load(path)
			if err != nil {
				return err
			}

			fmt.Println(ui.Banner())
			if _, statErr := os.Stat(path); os.IsNotExist(statErr) {
				fmt.Println(ui.Info(fmt.Sprintf("No configuration file found at %s", path)))
				fmt.Println(ui.Info("Run `spring-create config init` or `spring-create config set --group com.example` to save defaults."))
				return nil
			}

			fmt.Println(ui.Info(fmt.Sprintf("Configuration path: %s", path)))
			fmt.Println()
			fmt.Println(ui.SummaryLine("Build", emptyFallback(cfg.Defaults.Build, "(unset)")))
			fmt.Println(ui.SummaryLine("Language", emptyFallback(cfg.Defaults.Language, "(unset)")))
			fmt.Println(ui.SummaryLine("Java", emptyFallback(cfg.Defaults.Java, "(unset)")))
			fmt.Println(ui.SummaryLine("Spring Boot", emptyFallback(cfg.Defaults.Boot, "(unset)")))
			fmt.Println(ui.SummaryLine("Group ID", emptyFallback(cfg.Defaults.Group, "(unset)")))
			fmt.Println(ui.SummaryLine("Config Format", emptyFallback(cfg.Defaults.ConfigFormat, "(unset)")))
			deps := "(none)"
			if len(cfg.Dependencies) > 0 {
				deps = strings.Join(cfg.Dependencies, ", ")
			}
			fmt.Println(ui.SummaryLine("Dependencies", deps))
			return nil
		},
	}

	configCmd.AddCommand(newConfigInitCmd())
	configCmd.AddCommand(newConfigSetCmd())
	configCmd.AddCommand(newConfigResetCmd())
	return configCmd
}

func newConfigInitCmd() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Create a default configuration file at ~/.spring-create/config.yaml",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := config.DefaultPath()
			if err != nil {
				return err
			}
			if _, statErr := os.Stat(path); statErr == nil && !force {
				return fmt.Errorf("configuration file already exists at %s (use --force to overwrite)", path)
			}
			if err := config.Save(path, config.DefaultConfig()); err != nil {
				return err
			}
			fmt.Println(ui.Success(fmt.Sprintf("Created default configuration at %s", path)))
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "Overwrite existing configuration file")
	return cmd
}

func newConfigSetCmd() *cobra.Command {
	var (
		build        string
		language     string
		java         string
		boot         string
		group        string
		configFormat string
		deps         []string
	)

	cmd := &cobra.Command{
		Use:   "set",
		Short: "Update saved default preferences",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := config.DefaultPath()
			if err != nil {
				return err
			}
			cfg, err := config.Load(path)
			if err != nil {
				return err
			}

			changed := false
			if cmd.Flags().Changed("build") {
				cfg.Defaults.Build = build
				changed = true
			}
			if cmd.Flags().Changed("language") {
				cfg.Defaults.Language = language
				changed = true
			}
			if cmd.Flags().Changed("java") {
				cfg.Defaults.Java = java
				changed = true
			}
			if cmd.Flags().Changed("boot") {
				cfg.Defaults.Boot = boot
				changed = true
			}
			if cmd.Flags().Changed("group") {
				cfg.Defaults.Group = group
				changed = true
			}
			if cmd.Flags().Changed("config-format") {
				cfg.Defaults.ConfigFormat = configFormat
				changed = true
			}
			if cmd.Flags().Changed("deps") {
				cfg.Dependencies = cleanDeps(deps)
				changed = true
			}

			if !changed {
				return fmt.Errorf("no settings provided; use --group, --build, --java, --boot, --language, --config-format, or --deps")
			}

			if err := config.Save(path, cfg); err != nil {
				return err
			}
			fmt.Println(ui.Success(fmt.Sprintf("Updated configuration at %s", path)))
			return nil
		},
	}

	cmd.Flags().StringVar(&build, "build", "", "Default build tool (maven, gradle, gradle-kotlin)")
	cmd.Flags().StringVar(&language, "language", "", "Default language (java, kotlin, groovy)")
	cmd.Flags().StringVar(&java, "java", "", "Default Java version")
	cmd.Flags().StringVar(&boot, "boot", "", "Default Spring Boot version")
	cmd.Flags().StringVar(&group, "group", "", "Default Group ID")
	cmd.Flags().StringVar(&configFormat, "config-format", "", "Default configuration file format (properties, yaml)")
	cmd.Flags().StringSliceVar(&deps, "deps", nil, "Default comma-separated dependencies")
	return cmd
}

func newConfigResetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "reset",
		Short: "Reset saved configuration to defaults by removing config.yaml",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := config.DefaultPath()
			if err != nil {
				return err
			}
			if err := config.Reset(path); err != nil {
				return err
			}
			fmt.Println(ui.Success(fmt.Sprintf("Reset configuration (%s removed)", path)))
			return nil
		},
	}
}

func emptyFallback(val, fallback string) string {
	if strings.TrimSpace(val) == "" {
		return fallback
	}
	return val
}
