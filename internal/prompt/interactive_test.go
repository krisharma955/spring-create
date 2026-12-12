package prompt

import (
	"testing"

	"github.com/krisharma955/spring-create/internal/generator"
)

func TestConfigurationFileFormatInteractiveOptionsAndDefault(t *testing.T) {
	meta := &generator.Metadata{
		ConfigurationFileFormat: generator.SelectSection{
			Type:    "single-select",
			Default: "properties",
			Values: []generator.SelectOption{
				{ID: "properties", Name: "Properties"},
				{ID: "yaml", Name: "YAML"},
			},
		},
	}

	opts := selectOptions(meta.ConfigurationFileFormat.Values)
	if len(opts) != 2 {
		t.Fatalf("expected 2 options, got %d", len(opts))
	}
	if opts[0].Key != "Properties" || opts[0].Value != "properties" {
		t.Errorf("unexpected first option: %+v", opts[0])
	}
	if opts[1].Key != "YAML" || opts[1].Value != "yaml" {
		t.Errorf("unexpected second option: %+v", opts[1])
	}

	cfg := &generator.ProjectConfig{}
	applyInteractiveDefaults(cfg, meta)
	if cfg.ConfigurationFileFormat != "properties" {
		t.Errorf("expected metadata default 'properties' to be preselected, got %q", cfg.ConfigurationFileFormat)
	}

	// Explicit value (e.g. from saved config or flag) is preserved
	explicitCfg := &generator.ProjectConfig{ConfigurationFileFormat: "yaml"}
	applyInteractiveDefaults(explicitCfg, meta)
	if explicitCfg.ConfigurationFileFormat != "yaml" {
		t.Errorf("expected explicit 'yaml' to be preserved, got %q", explicitCfg.ConfigurationFileFormat)
	}

	if got := formatConfigLabel("yaml"); got != "YAML" {
		t.Errorf("expected YAML label, got %q", got)
	}
	if got := formatConfigLabel("properties"); got != "Properties" {
		t.Errorf("expected Properties label, got %q", got)
	}
}
