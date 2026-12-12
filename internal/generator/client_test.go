package generator

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const sampleMetadataJSON = `{
  "type": {
    "type": "action",
    "default": "maven-project",
    "values": [
      {
        "id": "maven-project",
        "name": "Maven",
        "action": "/starter.zip",
        "tags": {"build": "maven", "format": "project"}
      },
      {
        "id": "gradle-project",
        "name": "Gradle - Groovy",
        "action": "/starter.zip",
        "tags": {"build": "gradle", "format": "project"}
      }
    ]
  },
  "language": {
    "type": "single-select",
    "default": "java",
    "values": [
      {"id": "java", "name": "Java"},
      {"id": "kotlin", "name": "Kotlin"}
    ]
  },
  "bootVersion": {
    "type": "single-select",
    "default": "3.4.0",
    "values": [
      {"id": "3.4.0", "name": "3.4.0"},
      {"id": "3.3.5", "name": "3.3.5"}
    ]
  },
  "javaVersion": {
    "type": "single-select",
    "default": "17",
    "values": [
      {"id": "21", "name": "21"},
      {"id": "17", "name": "17"}
    ]
  },
  "packaging": {
    "type": "single-select",
    "default": "jar",
    "values": [
      {"id": "jar", "name": "Jar"}
    ]
  },
  "configurationFileFormat": {
    "type": "single-select",
    "default": "properties",
    "values": [
      {"id": "properties", "name": "Properties"},
      {"id": "yaml", "name": "YAML"}
    ]
  },
  "groupId": {"type": "text", "default": "com.example"},
  "artifactId": {"type": "text", "default": "demo"},
  "name": {"type": "text", "default": "demo"},
  "packageName": {"type": "text", "default": "com.example.demo"},
  "dependencies": {
    "type": "hierarchical-multi-select",
    "values": [
      {
        "name": "Web",
        "values": [
          {"id": "web", "name": "Spring Web", "description": "Build web applications using Spring MVC."}
        ]
      },
      {
        "name": "SQL",
        "values": [
          {"id": "data-jpa", "name": "Spring Data JPA", "description": "Persist data in SQL stores."},
          {"id": "postgresql", "name": "PostgreSQL Driver", "description": "A JDBC and R2DBC driver."}
        ]
      }
    ]
  }
}`

func TestFetchMetadataSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/metadata/client" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(sampleMetadataJSON))
	}))
	defer srv.Close()

	client := NewClient(srv.URL, 5*time.Second)
	meta, err := client.FetchMetadata(context.Background())
	if err != nil {
		t.Fatalf("FetchMetadata failed: %v", err)
	}

	if meta.Type.Default != "maven-project" {
		t.Errorf("expected default type maven-project, got %s", meta.Type.Default)
	}
	if !meta.HasJavaVersion("21") {
		t.Errorf("expected Java 21 to be supported")
	}
	if meta.HasJavaVersion("8") {
		t.Errorf("did not expect Java 8 to be supported")
	}
	if dep, ok := meta.FindDependency("web"); !ok || dep.Name != "Spring Web" {
		t.Errorf("expected to find web dependency, got %+v (ok=%v)", dep, ok)
	}
	if buildID, ok := meta.ResolveBuildType("gradle"); !ok || buildID != "gradle-project" {
		t.Errorf("expected gradle -> gradle-project, got %s (ok=%v)", buildID, ok)
	}
	if meta.ConfigurationFileFormat.Default != "properties" {
		t.Errorf("expected default configurationFileFormat properties, got %s", meta.ConfigurationFileFormat.Default)
	}
	if len(meta.ConfigurationFileFormat.Values) != 2 {
		t.Fatalf("expected 2 configurationFileFormat values, got %d", len(meta.ConfigurationFileFormat.Values))
	}
	if !meta.HasConfigurationFileFormat("properties") || !meta.HasConfigurationFileFormat("yaml") {
		t.Errorf("expected properties and yaml to be supported configuration formats")
	}
}

func TestBuildStarterQueryConfigurationFileFormat(t *testing.T) {
	baseCfg := ProjectConfig{
		Name:        "demo",
		GroupID:     "com.example",
		ArtifactID:  "demo",
		PackageName: "com.example.demo",
		BuildTool:   "maven-project",
		Language:    "java",
		JavaVersion: "21",
		BootVersion: "3.4.0",
	}

	emptyQuery := baseCfg.BuildStarterQuery()
	if emptyQuery.Has("configurationFileFormat") {
		t.Errorf("expected empty ConfigurationFileFormat not to set query parameter, got %q", emptyQuery.Get("configurationFileFormat"))
	}
	if emptyQuery.Get("type") != "maven-project" || emptyQuery.Get("language") != "java" || emptyQuery.Get("bootVersion") != "3.4.0" {
		t.Errorf("unexpected existing query parameters: %v", emptyQuery)
	}

	propsCfg := baseCfg
	propsCfg.ConfigurationFileFormat = "properties"
	if got := propsCfg.BuildStarterQuery().Get("configurationFileFormat"); got != "properties" {
		t.Errorf("expected configurationFileFormat=properties, got %q", got)
	}

	yamlCfg := baseCfg
	yamlCfg.ConfigurationFileFormat = "yaml"
	if got := yamlCfg.BuildStarterQuery().Get("configurationFileFormat"); got != "yaml" {
		t.Errorf("expected configurationFileFormat=yaml, got %q", got)
	}
}

func TestGenerateProjectSuccessAndError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/starter.zip" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		deps := r.URL.Query().Get("dependencies")
		if strings.Contains(deps, "invalid-dep") {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"message":"Unknown dependency 'invalid-dep'"}`))
			return
		}
		w.Header().Set("Content-Type", "application/zip")
		_, _ = w.Write([]byte("PK\x03\x04fakezip"))
	}))
	defer srv.Close()

	client := NewClient(srv.URL, 5*time.Second)

	resp, err := client.GenerateProject(context.Background(), &ProjectConfig{
		Name:         "subnet",
		GroupID:      "com.krish",
		ArtifactID:   "subnet",
		PackageName:  "com.krish.subnet",
		BuildTool:    "maven-project",
		Language:     "java",
		JavaVersion:  "21",
		BootVersion:  "3.4.0",
		Dependencies: []string{"web", "data-jpa"},
	})
	if err != nil {
		t.Fatalf("GenerateProject failed: %v", err)
	}
	data, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.HasPrefix(string(data), "PK") {
		t.Errorf("expected zip bytes, got %q", string(data))
	}

	_, err = client.GenerateProject(context.Background(), &ProjectConfig{
		Dependencies: []string{"invalid-dep"},
	})
	if err == nil {
		t.Fatal("expected error for invalid dependency, got nil")
	}
	if !strings.Contains(err.Error(), "Unknown dependency") {
		t.Errorf("expected error to contain API message, got %v", err)
	}
}
