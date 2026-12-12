package prompt

import (
	"errors"
	"fmt"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/krisharma955/spring-create/internal/generator"
	"github.com/krisharma955/spring-create/internal/selector"
	"github.com/krisharma955/spring-create/internal/ui"
	"github.com/krisharma955/spring-create/internal/validator"
)

// ErrCancelled is returned when the user aborts the interactive prompt.
var ErrCancelled = errors.New("project creation cancelled by user")

// RunInteractive collects project configuration interactively using Huh forms.
// Pre-populated fields on cfg are used as defaults.
func RunInteractive(cfg *generator.ProjectConfig, meta *generator.Metadata) (*generator.ProjectConfig, error) {
	if cfg == nil {
		cfg = &generator.ProjectConfig{}
	}

	if cfg.Name == "" {
		cfg.Name = meta.Name.Default
		if cfg.Name == "" {
			cfg.Name = "demo"
		}
	}
	applyInteractiveDefaults(cfg, meta)

	// Step 1: Project Identity
	identityForm := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Project name").
				Value(&cfg.Name).
				Validate(validator.ValidateProjectName),
			huh.NewInput().
				Title("Group ID").
				Value(&cfg.GroupID).
				Validate(validator.ValidateGroupID),
		),
	).WithTheme(huh.ThemeCharm())

	if err := identityForm.Run(); err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return nil, ErrCancelled
		}
		return nil, err
	}

	if cfg.ArtifactID == "" {
		cfg.ArtifactID = validator.SanitizeArtifactID(cfg.Name)
	}
	if cfg.PackageName == "" {
		cfg.PackageName = validator.DefaultPackageName(cfg.GroupID, cfg.ArtifactID)
	}

	// Step 2: Artifact, Package & Output Directory
	detailsForm := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Artifact ID").
				Value(&cfg.ArtifactID).
				Validate(validator.ValidateArtifactID),
			huh.NewInput().
				Title("Package name").
				Value(&cfg.PackageName).
				Validate(validator.ValidatePackageName),
			huh.NewInput().
				Title("Output directory").
				Description("Where the project will be generated").
				Placeholder("./"+cfg.ArtifactID).
				Value(&cfg.OutputDir).
				Validate(func(s string) error {
					if strings.TrimSpace(s) == "" {
						return nil // will default to ./<artifactID>
					}
					return validator.ValidateOutputDir(s, cfg.Force)
				}),
		),
	).WithTheme(huh.ThemeCharm())

	if err := detailsForm.Run(); err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return nil, ErrCancelled
		}
		return nil, err
	}

	if strings.TrimSpace(cfg.OutputDir) == "" {
		cfg.OutputDir = "./" + cfg.ArtifactID
	}

	// Step 3: Build Tool, Language, Java, Spring Boot
	buildOpts := buildToolOptions(meta)
	langOpts := selectOptions(meta.Language.Values)
	javaOpts := selectOptions(meta.JavaVersion.Values)
	bootOpts := selectOptions(meta.BootVersion.Values)
	configOpts := selectOptions(meta.ConfigurationFileFormat.Values)

	stackFields := []huh.Field{
		huh.NewSelect[string]().
			Title("Build tool").
			Options(buildOpts...).
			Value(&cfg.BuildTool),
		huh.NewSelect[string]().
			Title("Language").
			Options(langOpts...).
			Value(&cfg.Language),
		huh.NewSelect[string]().
			Title("Java version").
			Options(javaOpts...).
			Value(&cfg.JavaVersion),
		huh.NewSelect[string]().
			Title("Spring Boot version").
			Options(bootOpts...).
			Value(&cfg.BootVersion),
	}
	if len(configOpts) > 0 {
		stackFields = append(stackFields,
			huh.NewSelect[string]().
				Title("Configuration file").
				Options(configOpts...).
				Value(&cfg.ConfigurationFileFormat),
		)
	}

	stackForm := huh.NewForm(
		huh.NewGroup(stackFields...),
	).WithTheme(huh.ThemeCharm())

	if err := stackForm.Run(); err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return nil, ErrCancelled
		}
		return nil, err
	}

	// Step 4: Persistent Dependency Selector (Bubble Tea)
	if len(meta.AllDependencies()) > 0 {
		selected, err := selector.Run(meta, cfg.Dependencies)
		if err != nil {
			if errors.Is(err, selector.ErrCancelled) {
				return nil, ErrCancelled
			}
			return nil, err
		}
		cfg.Dependencies = selected
	}

	// Step 5: Review & Confirm
	printSummary(cfg)
	confirm := true
	confirmForm := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title("Generate project with this configuration?").
				Affirmative("Yes, generate").
				Negative("Cancel").
				Value(&confirm),
		),
	).WithTheme(huh.ThemeCharm())

	if err := confirmForm.Run(); err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return nil, ErrCancelled
		}
		return nil, err
	}
	if !confirm {
		return nil, ErrCancelled
	}

	return cfg, nil
}

func buildToolOptions(meta *generator.Metadata) []huh.Option[string] {
	var opts []huh.Option[string]
	for _, t := range meta.Type.Values {
		if t.Tags["format"] == "project" || len(t.Tags) == 0 {
			opts = append(opts, huh.NewOption(t.Name, t.ID))
		}
	}
	if len(opts) == 0 {
		for _, t := range meta.Type.Values {
			opts = append(opts, huh.NewOption(t.Name, t.ID))
		}
	}
	return opts
}

func selectOptions(values []generator.SelectOption) []huh.Option[string] {
	opts := make([]huh.Option[string], 0, len(values))
	for _, v := range values {
		opts = append(opts, huh.NewOption(v.Name, v.ID))
	}
	return opts
}

func printSummary(cfg *generator.ProjectConfig) {
	deps := "none"
	if len(cfg.Dependencies) > 0 {
		deps = fmt.Sprintf("%d selected (%s)", len(cfg.Dependencies), strings.Join(cfg.Dependencies, ", "))
	}

	lines := []string{
		ui.SummaryLine("Project", cfg.Name),
		ui.SummaryLine("Group / Artifact", cfg.GroupID+":"+cfg.ArtifactID),
		ui.SummaryLine("Package", cfg.PackageName),
		ui.SummaryLine("Build Tool", cfg.BuildTool),
		ui.SummaryLine("Language / Java", cfg.Language+" "+cfg.JavaVersion),
		ui.SummaryLine("Spring Boot", cfg.BootVersion),
		ui.SummaryLine("Configuration", formatConfigLabel(cfg.ConfigurationFileFormat)),
		ui.SummaryLine("Dependencies", deps),
		ui.SummaryLine("Output Dir", cfg.OutputDir),
	}
	fmt.Println()
	fmt.Println(ui.BoxStyle.Render(strings.Join(lines, "\n")))
	fmt.Println()
}

func formatConfigLabel(format string) string {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "yaml":
		return "YAML"
	case "properties":
		return "Properties"
	case "":
		return "Properties"
	default:
		return format
	}
}

func applyInteractiveDefaults(cfg *generator.ProjectConfig, meta *generator.Metadata) {
	if cfg.GroupID == "" {
		cfg.GroupID = meta.GroupID.Default
		if cfg.GroupID == "" {
			cfg.GroupID = "com.example"
		}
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
}
