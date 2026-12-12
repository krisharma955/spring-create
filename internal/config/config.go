package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/krisharma955/spring-create/internal/generator"
	"github.com/krisharma955/spring-create/internal/validator"
	"gopkg.in/yaml.v3"
)

// Defaults stores the user's preferred project defaults.
type Defaults struct {
	Build        string `yaml:"build,omitempty"`
	Language     string `yaml:"language,omitempty"`
	Java         string `yaml:"java,omitempty"`
	Boot         string `yaml:"boot,omitempty"`
	Group        string `yaml:"group,omitempty"`
	ConfigFormat string `yaml:"config-format,omitempty"`
}

// Config represents ~/.spring-create/config.yaml.
type Config struct {
	Defaults     Defaults `yaml:"defaults,omitempty"`
	Dependencies []string `yaml:"dependencies,omitempty"`
}

// DefaultConfig returns a sensible starter configuration.
func DefaultConfig() *Config {
	return &Config{
		Defaults: Defaults{
			Build:    "maven",
			Language: "java",
			Java:     "21",
			Group:    "com.example",
		},
		Dependencies: []string{"web"},
	}
}

// DefaultPath returns ~/.spring-create/config.yaml.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("determining home directory: %w", err)
	}
	return filepath.Join(home, ".spring-create", "config.yaml"), nil
}

// Load reads and validates the configuration from path.
// If the file does not exist, it returns an empty Config and nil error.
func Load(path string) (*Config, error) {
	if path == "" {
		var err error
		path, err = DefaultPath()
		if err != nil {
			return &Config{}, nil
		}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{}, nil
		}
		return nil, fmt.Errorf("reading config file %q: %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config file %q: %w", path, err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config file %q: %w", path, err)
	}

	return &cfg, nil
}

// Save validates and writes cfg to path as YAML.
func Save(path string, cfg *Config) error {
	if cfg == nil {
		return fmt.Errorf("config cannot be nil")
	}
	if err := cfg.Validate(); err != nil {
		return err
	}
	if path == "" {
		var err error
		path, err = DefaultPath()
		if err != nil {
			return err
		}
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("serializing config: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("writing config file %q: %w", path, err)
	}
	return nil
}

// Reset removes the configuration file if it exists.
func Reset(path string) error {
	if path == "" {
		var err error
		path, err = DefaultPath()
		if err != nil {
			return err
		}
	}
	err := os.Remove(path)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("removing config file %q: %w", path, err)
	}
	return nil
}

// Validate checks the configuration fields for basic correctness.
func (c *Config) Validate() error {
	if c.Defaults.Group != "" {
		if err := validator.ValidateGroupID(c.Defaults.Group); err != nil {
			return err
		}
	}
	if c.Defaults.Build != "" {
		b := strings.ToLower(strings.TrimSpace(c.Defaults.Build))
		switch b {
		case "maven", "gradle", "gradle-kotlin", "maven-project", "gradle-project", "gradle-project-kotlin":
		default:
			return fmt.Errorf("unsupported default build tool %q", c.Defaults.Build)
		}
	}
	if c.Defaults.Language != "" {
		l := strings.ToLower(strings.TrimSpace(c.Defaults.Language))
		switch l {
		case "java", "kotlin", "groovy":
		default:
			return fmt.Errorf("unsupported default language %q", c.Defaults.Language)
		}
	}
	if c.Defaults.ConfigFormat != "" {
		normalized, err := validator.ValidateConfigurationFileFormat(c.Defaults.ConfigFormat)
		if err != nil {
			return err
		}
		c.Defaults.ConfigFormat = normalized
	}
	return nil
}

// ApplyToProjectConfig populates unset fields on projCfg from userCfg.
// Any field already set on projCfg (e.g., via CLI flags) is preserved.
func ApplyToProjectConfig(userCfg *Config, projCfg *generator.ProjectConfig) {
	if userCfg == nil || projCfg == nil {
		return
	}
	if projCfg.BuildTool == "" && userCfg.Defaults.Build != "" {
		projCfg.BuildTool = userCfg.Defaults.Build
	}
	if projCfg.Language == "" && userCfg.Defaults.Language != "" {
		projCfg.Language = userCfg.Defaults.Language
	}
	if projCfg.JavaVersion == "" && userCfg.Defaults.Java != "" {
		projCfg.JavaVersion = userCfg.Defaults.Java
	}
	if projCfg.BootVersion == "" && userCfg.Defaults.Boot != "" {
		projCfg.BootVersion = userCfg.Defaults.Boot
	}
	if projCfg.GroupID == "" && userCfg.Defaults.Group != "" {
		projCfg.GroupID = userCfg.Defaults.Group
	}
	if projCfg.ConfigurationFileFormat == "" && userCfg.Defaults.ConfigFormat != "" {
		projCfg.ConfigurationFileFormat = userCfg.Defaults.ConfigFormat
	}
	if len(projCfg.Dependencies) == 0 && len(userCfg.Dependencies) > 0 {
		projCfg.Dependencies = append([]string(nil), userCfg.Dependencies...)
	}
}
