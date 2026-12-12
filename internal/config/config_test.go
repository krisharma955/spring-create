package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/krisharma955/spring-create/internal/generator"
)

func TestLoadMissingConfigReturnsEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nonexistent.yaml")
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("expected nil error for missing config, got: %v", err)
	}
	if cfg.Defaults.Group != "" || len(cfg.Dependencies) != 0 {
		t.Errorf("expected empty config, got: %+v", cfg)
	}
}

func TestSaveLoadAndResetConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".spring-create", "config.yaml")
	want := &Config{
		Defaults: Defaults{
			Build:    "maven",
			Language: "java",
			Java:     "21",
			Group:    "com.krish",
		},
		Dependencies: []string{"web", "data-jpa", "postgresql"},
	}

	if err := Save(path, want); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if got.Defaults.Group != "com.krish" || got.Defaults.Java != "21" || len(got.Dependencies) != 3 {
		t.Errorf("loaded config mismatch: %+v", got)
	}

	if err := Reset(path); err != nil {
		t.Fatalf("Reset failed: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("expected config file to be removed after reset")
	}
}

func TestLoadMalformedConfigFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.yaml")
	if err := os.WriteFile(path, []byte("defaults:\n  build: [invalid\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected error for malformed YAML, got nil")
	}
}

func TestLoadInvalidGroupIDFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.yaml")
	if err := os.WriteFile(path, []byte("defaults:\n  group: com..bad\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected error for invalid group ID in config")
	}
}

func TestApplyToProjectConfigPreservesFlags(t *testing.T) {
	userCfg := &Config{
		Defaults: Defaults{
			Build:    "maven",
			Language: "java",
			Java:     "21",
			Group:    "com.krish",
		},
		Dependencies: []string{"web", "lombok"},
	}
	projCfg := &generator.ProjectConfig{
		GroupID:      "org.override",
		Dependencies: []string{"webflux"},
	}

	ApplyToProjectConfig(userCfg, projCfg)

	if projCfg.GroupID != "org.override" {
		t.Errorf("expected CLI group override to win, got %s", projCfg.GroupID)
	}
	if len(projCfg.Dependencies) != 1 || projCfg.Dependencies[0] != "webflux" {
		t.Errorf("expected CLI deps override to win, got %v", projCfg.Dependencies)
	}
	if projCfg.JavaVersion != "21" || projCfg.BuildTool != "maven" {
		t.Errorf("expected saved defaults to fill unset fields, got %+v", projCfg)
	}
}

func TestConfigFormatPersistenceBackwardCompatAndPrecedence(t *testing.T) {
	// Older config file without config-format loads cleanly
	oldPath := filepath.Join(t.TempDir(), "old.yaml")
	if err := os.WriteFile(oldPath, []byte("defaults:\n  build: maven\n  group: com.krish\n"), 0644); err != nil {
		t.Fatal(err)
	}
	oldCfg, err := Load(oldPath)
	if err != nil {
		t.Fatalf("expected older config without config-format to load, got: %v", err)
	}
	if oldCfg.Defaults.ConfigFormat != "" {
		t.Errorf("expected empty ConfigFormat, got %q", oldCfg.Defaults.ConfigFormat)
	}

	// New config file persists config-format
	newPath := filepath.Join(t.TempDir(), "new.yaml")
	want := &Config{
		Defaults: Defaults{
			Build:        "maven",
			Language:     "java",
			Java:         "21",
			Group:        "com.krish",
			ConfigFormat: "yaml",
		},
	}
	if err := Save(newPath, want); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	got, err := Load(newPath)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if got.Defaults.ConfigFormat != "yaml" {
		t.Errorf("expected ConfigFormat 'yaml', got %q", got.Defaults.ConfigFormat)
	}

	// Invalid config-format is rejected
	badPath := filepath.Join(t.TempDir(), "bad.yaml")
	if err := os.WriteFile(badPath, []byte("defaults:\n  config-format: toml\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(badPath); err == nil {
		t.Fatal("expected error for invalid config-format in config")
	}

	// Saved default applies when unset, and CLI flag overrides saved default
	projDefault := &generator.ProjectConfig{}
	ApplyToProjectConfig(got, projDefault)
	if projDefault.ConfigurationFileFormat != "yaml" {
		t.Errorf("expected saved config-format 'yaml' to apply, got %q", projDefault.ConfigurationFileFormat)
	}

	projFlag := &generator.ProjectConfig{ConfigurationFileFormat: "properties"}
	ApplyToProjectConfig(got, projFlag)
	if projFlag.ConfigurationFileFormat != "properties" {
		t.Errorf("expected CLI flag 'properties' to override saved default, got %q", projFlag.ConfigurationFileFormat)
	}
}
