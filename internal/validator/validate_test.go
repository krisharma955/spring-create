package validator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/krisharma955/spring-create/internal/generator"
)

func TestValidateInputs(t *testing.T) {
	if err := ValidateProjectName("subnet"); err != nil {
		t.Errorf("valid project name failed: %v", err)
	}
	if err := ValidateProjectName(""); err == nil {
		t.Error("expected empty project name to fail")
	}
	if err := ValidateProjectName("../bad"); err == nil {
		t.Error("expected path traversal project name to fail")
	}

	if err := ValidateGroupID("com.krish"); err != nil {
		t.Errorf("valid group ID failed: %v", err)
	}
	if err := ValidateGroupID("com..krish"); err == nil {
		t.Error("expected malformed group ID to fail")
	}

	if err := ValidateArtifactID("my-api"); err != nil {
		t.Errorf("valid artifact ID failed: %v", err)
	}
	if err := ValidateArtifactID("MyAPI"); err == nil {
		t.Error("expected uppercase artifact ID to fail")
	}

	if err := ValidatePackageName("com.krish.subnet"); err != nil {
		t.Errorf("valid package name failed: %v", err)
	}
	if err := ValidatePackageName("com.krish.my-api"); err == nil {
		t.Error("expected hyphenated package name to fail")
	}
}

func TestValidateConfigAgainstMetadata(t *testing.T) {
	meta := &generator.Metadata{
		Type: generator.TypeSection{
			Default: "maven-project",
			Values: []generator.TypeOption{
				{ID: "maven-project", Name: "Maven", Tags: map[string]string{"build": "maven", "format": "project"}},
				{ID: "gradle-project", Name: "Gradle", Tags: map[string]string{"build": "gradle", "format": "project"}},
			},
		},
		Language: generator.SelectSection{
			Default: "java",
			Values:  []generator.SelectOption{{ID: "java", Name: "Java"}},
		},
		JavaVersion: generator.SelectSection{
			Default: "21",
			Values:  []generator.SelectOption{{ID: "21", Name: "21"}, {ID: "17", Name: "17"}},
		},
		BootVersion: generator.SelectSection{
			Default: "3.4.0",
			Values:  []generator.SelectOption{{ID: "3.4.0", Name: "3.4.0"}},
		},
		Dependencies: generator.DependencySection{
			Values: []generator.DependencyGroup{
				{Name: "Web", Values: []generator.DependencyItem{{ID: "web", Name: "Spring Web"}}},
			},
		},
	}

	dest := filepath.Join(t.TempDir(), "subnet")
	cfg := &generator.ProjectConfig{
		Name:         "subnet",
		GroupID:      "com.krish",
		ArtifactID:   "subnet",
		PackageName:  "com.krish.subnet",
		BuildTool:    "maven",
		Language:     "java",
		JavaVersion:  "21",
		BootVersion:  "3.4.0",
		Dependencies: []string{"web"},
		OutputDir:    dest,
	}

	if err := ValidateConfig(cfg, meta); err != nil {
		t.Fatalf("expected valid config, got: %v", err)
	}
	if cfg.BuildTool != "maven-project" {
		t.Errorf("expected BuildTool to resolve to maven-project, got %s", cfg.BuildTool)
	}

	// Invalid dependency
	badCfg := *cfg
	badCfg.Dependencies = []string{"nonexistent"}
	if err := ValidateConfig(&badCfg, meta); err == nil {
		t.Error("expected error for unsupported dependency")
	}

	// Existing non-empty dir without force
	if err := os.MkdirAll(dest, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dest, "file.txt"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := ValidateConfig(cfg, meta); err == nil {
		t.Error("expected error for existing non-empty directory")
	}
	cfg.Force = true
	if err := ValidateConfig(cfg, meta); err != nil {
		t.Errorf("expected force=true to allow existing dir, got: %v", err)
	}
}

func TestValidateConfigurationFileFormat(t *testing.T) {
	cases := []struct {
		input string
		want  string
		ok    bool
	}{
		{"properties", "properties", true},
		{"yaml", "yaml", true},
		{"YAML", "yaml", true},
		{" Properties ", "properties", true},
		{"toml", "", false},
	}

	for _, tc := range cases {
		got, err := ValidateConfigurationFileFormat(tc.input)
		if tc.ok {
			if err != nil {
				t.Errorf("ValidateConfigurationFileFormat(%q) unexpected error: %v", tc.input, err)
			}
			if got != tc.want {
				t.Errorf("ValidateConfigurationFileFormat(%q) = %q, want %q", tc.input, got, tc.want)
			}
		} else {
			if err == nil {
				t.Errorf("ValidateConfigurationFileFormat(%q) expected error, got nil", tc.input)
			}
		}
	}

	_, err := ValidateConfigurationFileFormat("toml")
	wantErr := `unsupported configuration format "toml"; supported formats: properties, yaml`
	if err == nil || err.Error() != wantErr {
		t.Errorf("expected error %q, got %v", wantErr, err)
	}

	meta := &generator.Metadata{
		Type: generator.TypeSection{
			Default: "maven-project",
			Values:  []generator.TypeOption{{ID: "maven-project", Name: "Maven"}},
		},
		ConfigurationFileFormat: generator.SelectSection{
			Default: "properties",
			Values: []generator.SelectOption{
				{ID: "properties", Name: "Properties"},
			},
		},
	}

	cfg := &generator.ProjectConfig{
		Name:                    "demo",
		GroupID:                 "com.example",
		ArtifactID:              "demo",
		PackageName:             "com.example.demo",
		BuildTool:               "maven-project",
		ConfigurationFileFormat: "YAML",
		OutputDir:               filepath.Join(t.TempDir(), "demo"),
	}
	if err := ValidateConfig(cfg, meta); err == nil {
		t.Error("expected error when yaml is not in metadata ConfigurationFileFormat.Values")
	}

	meta.ConfigurationFileFormat.Values = append(meta.ConfigurationFileFormat.Values, generator.SelectOption{ID: "yaml", Name: "YAML"})
	if err := ValidateConfig(cfg, meta); err != nil {
		t.Fatalf("expected normalized YAML to be valid, got: %v", err)
	}
	if cfg.ConfigurationFileFormat != "yaml" {
		t.Errorf("expected normalized ConfigurationFileFormat 'yaml', got %q", cfg.ConfigurationFileFormat)
	}
}
