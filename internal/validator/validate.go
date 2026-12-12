package validator

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/krisharma955/spring-create/internal/generator"
)

var (
	projectNameRegex = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*$`)
	groupIDRegex     = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*(\.[a-zA-Z_][a-zA-Z0-9_]*)*$`)
	artifactIDRegex  = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)
	packageRegex     = regexp.MustCompile(`^[a-z_][a-z0-9_]*(\.[a-z_][a-z0-9_]*)*$`)
)

// ValidateProjectName checks that the project name is non-empty and filesystem-safe.
func ValidateProjectName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("project name cannot be empty")
	}
	if !projectNameRegex.MatchString(name) {
		return fmt.Errorf("invalid project name %q: must start with alphanumeric and contain only letters, numbers, '.', '_', or '-'", name)
	}
	return nil
}

// ValidateGroupID checks that the Maven/Gradle group ID is a valid reverse-domain identifier.
func ValidateGroupID(groupID string) error {
	groupID = strings.TrimSpace(groupID)
	if groupID == "" {
		return fmt.Errorf("group ID cannot be empty")
	}
	if !groupIDRegex.MatchString(groupID) {
		return fmt.Errorf("invalid group ID %q: must be dot-separated Java identifiers (e.g., com.example)", groupID)
	}
	return nil
}

// ValidateArtifactID checks that the artifact ID is valid.
func ValidateArtifactID(artifactID string) error {
	artifactID = strings.TrimSpace(artifactID)
	if artifactID == "" {
		return fmt.Errorf("artifact ID cannot be empty")
	}
	if !artifactIDRegex.MatchString(artifactID) {
		return fmt.Errorf("invalid artifact ID %q: must be lowercase alphanumeric with optional '.', '_', or '-'", artifactID)
	}
	return nil
}

// ValidatePackageName checks that the Java package name is valid.
func ValidatePackageName(pkg string) error {
	pkg = strings.TrimSpace(pkg)
	if pkg == "" {
		return fmt.Errorf("package name cannot be empty")
	}
	if !packageRegex.MatchString(pkg) {
		return fmt.Errorf("invalid package name %q: must be lowercase dot-separated Java identifiers (e.g., com.example.demo)", pkg)
	}
	return nil
}

// ValidateConfigurationFileFormat validates and normalizes the Spring configuration file format.
func ValidateConfigurationFileFormat(format string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(format))
	switch normalized {
	case "properties", "yaml":
		return normalized, nil
	default:
		return "", fmt.Errorf("unsupported configuration format %q; supported formats: properties, yaml", format)
	}
}

// ValidateOutputDir checks that the output directory is writable and not a non-empty existing dir (unless force is true).
func ValidateOutputDir(dir string, force bool) error {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return fmt.Errorf("output directory cannot be empty")
	}

	info, err := os.Stat(dir)
	if err == nil {
		if !info.IsDir() {
			return fmt.Errorf("output path %q exists and is not a directory", dir)
		}
		entries, readErr := os.ReadDir(dir)
		if readErr != nil {
			return fmt.Errorf("cannot read output directory %q: %w", dir, readErr)
		}
		if len(entries) > 0 && !force {
			return fmt.Errorf("output directory %q already exists and is not empty (use --force to overwrite)", dir)
		}
		return nil
	}

	if !os.IsNotExist(err) {
		return fmt.Errorf("checking output directory %q: %w", dir, err)
	}

	// Check parent directory exists or can be checked
	parent := filepath.Dir(dir)
	if parentInfo, pErr := os.Stat(parent); pErr == nil && !parentInfo.IsDir() {
		return fmt.Errorf("parent path %q is not a directory", parent)
	}
	return nil
}

// SanitizeArtifactID converts a project name into a valid lowercase artifact ID.
func SanitizeArtifactID(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			b.WriteRune(r)
		} else if r == ' ' {
			b.WriteRune('-')
		}
	}
	res := strings.Trim(b.String(), "-._")
	if res == "" {
		return "demo"
	}
	return res
}

// DefaultPackageName derives a valid Java package name from groupID and artifactID.
func DefaultPackageName(groupID, artifactID string) string {
	clean := func(s string) string {
		s = strings.ToLower(s)
		s = strings.ReplaceAll(s, "-", "")
		s = strings.ReplaceAll(s, " ", "")
		return s
	}
	g := strings.Trim(clean(groupID), ".")
	a := strings.Trim(clean(artifactID), ".")
	if g == "" {
		g = "com.example"
	}
	if a == "" {
		a = "demo"
	}
	return g + "." + a
}

// ValidateConfig validates a complete ProjectConfig against Initializr metadata.
func ValidateConfig(cfg *generator.ProjectConfig, meta *generator.Metadata) error {
	if cfg == nil {
		return fmt.Errorf("project configuration is nil")
	}
	if err := ValidateProjectName(cfg.Name); err != nil {
		return err
	}
	if err := ValidateGroupID(cfg.GroupID); err != nil {
		return err
	}
	if err := ValidateArtifactID(cfg.ArtifactID); err != nil {
		return err
	}
	if err := ValidatePackageName(cfg.PackageName); err != nil {
		return err
	}
	if err := ValidateOutputDir(cfg.OutputDir, cfg.Force); err != nil {
		return err
	}
	if cfg.ConfigurationFileFormat != "" {
		normalized, err := ValidateConfigurationFileFormat(cfg.ConfigurationFileFormat)
		if err != nil {
			return err
		}
		cfg.ConfigurationFileFormat = normalized
	}

	if meta != nil {
		if resolved, ok := meta.ResolveBuildType(cfg.BuildTool); !ok {
			return fmt.Errorf("unsupported build tool %q", cfg.BuildTool)
		} else {
			cfg.BuildTool = resolved
		}

		if cfg.Language != "" && !meta.HasLanguage(cfg.Language) {
			return fmt.Errorf("unsupported language %q", cfg.Language)
		}

		if cfg.JavaVersion != "" && !meta.HasJavaVersion(cfg.JavaVersion) {
			return fmt.Errorf("unsupported Java version %q", cfg.JavaVersion)
		}

		if cfg.BootVersion != "" && !meta.HasBootVersion(cfg.BootVersion) {
			return fmt.Errorf("unsupported Spring Boot version %q", cfg.BootVersion)
		}

		if cfg.ConfigurationFileFormat != "" && len(meta.ConfigurationFileFormat.Values) > 0 && !meta.HasConfigurationFileFormat(cfg.ConfigurationFileFormat) {
			return fmt.Errorf("unsupported configuration format %q; supported formats: properties, yaml", cfg.ConfigurationFileFormat)
		}

		for _, depID := range cfg.Dependencies {
			if _, ok := meta.FindDependency(depID); !ok {
				return fmt.Errorf("unsupported dependency %q (run `spring-create list-deps` to see valid IDs)", depID)
			}
		}
	}

	return nil
}
