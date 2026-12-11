package prompt

import (
	"errors"
	"fmt"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/krisharma955/spring-create/internal/generator"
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

	stackForm := huh.NewForm(
		huh.NewGroup(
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
		),
	).WithTheme(huh.ThemeCharm())

	if err := stackForm.Run(); err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return nil, ErrCancelled
		}
		return nil, err
	}

	// Step 4: Dependencies Multi-Select
	depOpts := dependencyOptions(meta)
	if len(depOpts) > 0 {
		depForm := huh.NewForm(
			huh.NewGroup(
				huh.NewMultiSelect[string]().
					Title("Select dependencies").
					Description("Type / to filter, Space to toggle, Enter to confirm").
					Options(depOpts...).
					Height(15).
					Value(&cfg.Dependencies),
			),
		).WithTheme(huh.ThemeCharm())

		if err := depForm.Run(); err != nil {
			if errors.Is(err, huh.ErrUserAborted) {
				return nil, ErrCancelled
			}
			return nil, err
		}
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

func dependencyOptions(meta *generator.Metadata) []huh.Option[string] {
	var opts []huh.Option[string]
	for _, group := range meta.Dependencies.Values {
		for _, dep := range group.Values {
			label := fmt.Sprintf("[%s] %s — %s", group.Name, dep.Name, truncate(dep.Description, 50))
			opts = append(opts, huh.NewOption(label, dep.ID))
		}
	}
	return opts
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	if max <= 3 {
		return s[:max]
	}
	return s[:max-3] + "..."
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
		ui.SummaryLine("Dependencies", deps),
		ui.SummaryLine("Output Dir", cfg.OutputDir),
	}
	fmt.Println()
	fmt.Println(ui.BoxStyle.Render(strings.Join(lines, "\n")))
	fmt.Println()
}
