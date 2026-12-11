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
