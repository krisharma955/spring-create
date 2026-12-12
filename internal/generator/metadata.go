package generator

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const metadataAcceptHeader = "application/vnd.initializr.v2.2+json, application/json"

// Metadata represents the Spring Initializr /metadata/client response.
type Metadata struct {
	Dependencies            DependencySection `json:"dependencies"`
	Type                    TypeSection       `json:"type"`
	BootVersion             SelectSection     `json:"bootVersion"`
	JavaVersion             SelectSection     `json:"javaVersion"`
	Language                SelectSection     `json:"language"`
	Packaging               SelectSection     `json:"packaging"`
	ConfigurationFileFormat SelectSection     `json:"configurationFileFormat"`
	GroupID                 TextSection       `json:"groupId"`
	ArtifactID              TextSection       `json:"artifactId"`
	Name                    TextSection       `json:"name"`
	Description             TextSection       `json:"description"`
	PackageName             TextSection       `json:"packageName"`
}

type TextSection struct {
	Type    string `json:"type"`
	Default string `json:"default"`
}

type SelectOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type SelectSection struct {
	Type    string         `json:"type"`
	Default string         `json:"default"`
	Values  []SelectOption `json:"values"`
}

type TypeOption struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Action      string            `json:"action"`
	Tags        map[string]string `json:"tags"`
}

type TypeSection struct {
	Type    string       `json:"type"`
	Default string       `json:"default"`
	Values  []TypeOption `json:"values"`
}

type DependencyItem struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	VersionRange string `json:"versionRange,omitempty"`
}

type DependencyGroup struct {
	Name   string           `json:"name"`
	Values []DependencyItem `json:"values"`
}

type DependencySection struct {
	Type   string            `json:"type"`
	Values []DependencyGroup `json:"values"`
}

// FetchMetadata retrieves and parses metadata from /metadata/client.
func (c *InitializrClient) FetchMetadata(ctx context.Context) (*Metadata, error) {
	resp, err := c.doGet(ctx, "/metadata/client", metadataAcceptHeader)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, parseAPIError(resp)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 5*1024*1024))
	if err != nil {
		return nil, fmt.Errorf("reading metadata response: %w", err)
	}

	var meta Metadata
	if err := json.Unmarshal(body, &meta); err != nil {
		return nil, fmt.Errorf("parsing metadata JSON: %w", err)
	}

	return &meta, nil
}

// AllDependencies returns a flat list of all dependency items.
func (m *Metadata) AllDependencies() []DependencyItem {
	var all []DependencyItem
	for _, group := range m.Dependencies.Values {
		all = append(all, group.Values...)
	}
	return all
}

// FindDependency looks up a dependency by ID (case-insensitive).
func (m *Metadata) FindDependency(id string) (DependencyItem, bool) {
	target := strings.ToLower(strings.TrimSpace(id))
	for _, group := range m.Dependencies.Values {
		for _, dep := range group.Values {
			if strings.ToLower(dep.ID) == target {
				return dep, true
			}
		}
	}
	return DependencyItem{}, false
}

// HasJavaVersion checks whether the given Java version ID is supported.
func (m *Metadata) HasJavaVersion(version string) bool {
	for _, v := range m.JavaVersion.Values {
		if v.ID == version {
			return true
		}
	}
	return false
}

// HasBootVersion checks whether the given Spring Boot version ID is supported.
func (m *Metadata) HasBootVersion(version string) bool {
	for _, v := range m.BootVersion.Values {
		if v.ID == version {
			return true
		}
	}
	return false
}

// HasLanguage checks whether the given language ID is supported.
func (m *Metadata) HasLanguage(lang string) bool {
	for _, v := range m.Language.Values {
		if strings.EqualFold(v.ID, lang) {
			return true
		}
	}
	return false
}

// HasConfigurationFileFormat checks whether the given configuration file format ID is supported.
func (m *Metadata) HasConfigurationFileFormat(format string) bool {
	for _, v := range m.ConfigurationFileFormat.Values {
		if strings.EqualFold(v.ID, format) {
			return true
		}
	}
	return false
}

// ResolveBuildType maps a user-friendly build tool name ("maven", "gradle", "gradle-kotlin")
// or an exact Initializr type ID (e.g., "maven-project") to a valid Initializr type ID.
func (m *Metadata) ResolveBuildType(build string) (string, bool) {
	b := strings.ToLower(strings.TrimSpace(build))
	if b == "" {
		return m.Type.Default, m.Type.Default != ""
	}

	// Exact ID match first
	for _, t := range m.Type.Values {
		if strings.EqualFold(t.ID, b) {
			return t.ID, true
		}
	}

	// Friendly aliases
	switch b {
	case "maven":
		for _, t := range m.Type.Values {
			if t.Tags["build"] == "maven" && t.Tags["format"] == "project" {
				return t.ID, true
			}
		}
	case "gradle":
		for _, t := range m.Type.Values {
			if t.ID == "gradle-project" {
				return t.ID, true
			}
		}
		for _, t := range m.Type.Values {
			if t.Tags["build"] == "gradle" && t.Tags["format"] == "project" {
				return t.ID, true
			}
		}
	case "gradle-kotlin":
		for _, t := range m.Type.Values {
			if t.ID == "gradle-project-kotlin" {
				return t.ID, true
			}
		}
	}

	return "", false
}
