package generator

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// ProjectConfig holds all parameters needed to generate a Spring Boot project.
// This single model is shared across interactive and quick/flag modes.
type ProjectConfig struct {
	Name                    string
	GroupID                 string
	ArtifactID              string
	PackageName             string
	Description             string
	BuildTool               string // e.g., "maven-project" or "gradle-project" (or "maven"/"gradle")
	Language                string // e.g., "java"
	JavaVersion             string // e.g., "21"
	BootVersion             string // e.g., "3.4.0"
	Packaging               string // e.g., "jar"
	ConfigurationFileFormat string // e.g., "properties" or "yaml"
	Dependencies            []string
	OutputDir               string
	Force                   bool
}

// BuildStarterQuery constructs the URL query parameters for /starter.zip.
func (cfg *ProjectConfig) BuildStarterQuery() url.Values {
	q := url.Values{}
	if cfg.BuildTool != "" {
		q.Set("type", cfg.BuildTool)
	}
	if cfg.Language != "" {
		q.Set("language", cfg.Language)
	}
	if cfg.BootVersion != "" {
		q.Set("bootVersion", cfg.BootVersion)
	}
	if cfg.GroupID != "" {
		q.Set("groupId", cfg.GroupID)
	}
	if cfg.ArtifactID != "" {
		q.Set("artifactId", cfg.ArtifactID)
	}
	if cfg.Name != "" {
		q.Set("name", cfg.Name)
	}
	if cfg.Description != "" {
		q.Set("description", cfg.Description)
	}
	if cfg.PackageName != "" {
		q.Set("packageName", cfg.PackageName)
	}
	if cfg.Packaging != "" {
		q.Set("packaging", cfg.Packaging)
	}
	if cfg.JavaVersion != "" {
		q.Set("javaVersion", cfg.JavaVersion)
	}
	if cfg.ConfigurationFileFormat != "" {
		q.Set("configurationFileFormat", cfg.ConfigurationFileFormat)
	}
	if len(cfg.Dependencies) > 0 {
		q.Set("dependencies", strings.Join(cfg.Dependencies, ","))
	}
	return q
}

// GenerateProject calls GET /starter.zip on Spring Initializr and returns the open HTTP response.
// The caller is responsible for closing resp.Body.
func (c *InitializrClient) GenerateProject(ctx context.Context, cfg *ProjectConfig) (*http.Response, error) {
	if cfg == nil {
		return nil, fmt.Errorf("project configuration is required")
	}

	query := cfg.BuildStarterQuery().Encode()
	path := "/starter.zip"
	if query != "" {
		path += "?" + query
	}

	resp, err := c.doGet(ctx, path, "application/zip")
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		return nil, parseAPIError(resp)
	}

	return resp, nil
}
