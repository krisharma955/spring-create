package cmd

import (
	"archive/zip"
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testMetaJSON = `{
  "type": {
    "type": "action",
    "default": "maven-project",
    "values": [
      {"id": "maven-project", "name": "Maven", "tags": {"build": "maven", "format": "project"}},
      {"id": "gradle-project", "name": "Gradle", "tags": {"build": "gradle", "format": "project"}}
    ]
  },
  "language": {"type": "single-select", "default": "java", "values": [{"id": "java", "name": "Java"}]},
  "bootVersion": {"type": "single-select", "default": "3.4.0", "values": [{"id": "3.4.0", "name": "3.4.0"}]},
  "javaVersion": {"type": "single-select", "default": "21", "values": [{"id": "21", "name": "21"}, {"id": "17", "name": "17"}]},
  "packaging": {"type": "single-select", "default": "jar", "values": [{"id": "jar", "name": "Jar"}]},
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
      {"name": "Web", "values": [{"id": "web", "name": "Spring Web", "description": "Web"}]},
      {"name": "SQL", "values": [{"id": "data-jpa", "name": "Spring Data JPA", "description": "JPA"}]}
    ]
  }
}`

func makeFakeZipBytes(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	f, err := zw.Create("pom.xml")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.Write([]byte("<project><artifactId>subnet</artifactId></project>"))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestQuickModeWithFlags(t *testing.T) {
	zipBytes := makeFakeZipBytes(t)
	var capturedQuery string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/metadata/client":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(testMetaJSON))
		case "/starter.zip":
			capturedQuery = r.URL.RawQuery
			w.Header().Set("Content-Type", "application/zip")
			_, _ = w.Write(zipBytes)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	outDir := filepath.Join(t.TempDir(), "subnet")
	root := NewRootCmd()
	root.SetArgs([]string{
		"subnet",
		"--quick",
		"--group", "com.krish",
		"--build", "maven",
		"--java", "21",
		"--deps", "web,data-jpa",
		"--dir", outDir,
		"--api-url", srv.URL,
	})

	if err := root.Execute(); err != nil {
		t.Fatalf("quick mode failed: %v", err)
	}

	if !strings.Contains(capturedQuery, "groupId=com.krish") {
		t.Errorf("expected groupId=com.krish in query, got %s", capturedQuery)
	}
	if !strings.Contains(capturedQuery, "dependencies=web%2Cdata-jpa") {
		t.Errorf("expected dependencies=web,data-jpa in query, got %s", capturedQuery)
	}
	if _, err := os.Stat(filepath.Join(outDir, "pom.xml")); err != nil {
		t.Errorf("expected extracted pom.xml at %s: %v", outDir, err)
	}
}

func TestQuickModeInvalidDependencyFails(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(testMetaJSON))
	}))
	defer srv.Close()

	outDir := filepath.Join(t.TempDir(), "bad")
	root := NewRootCmd()
	root.SetArgs([]string{
		"bad",
		"--quick",
		"--deps", "does-not-exist",
		"--dir", outDir,
		"--api-url", srv.URL,
	})

	err := root.Execute()
	if err == nil {
		t.Fatal("expected error for invalid dependency, got nil")
	}
	if !strings.Contains(err.Error(), "unsupported dependency") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestQuickModeConfigFormatFlagsAndDefault(t *testing.T) {
	zipBytes := makeFakeZipBytes(t)

	for _, tc := range []struct {
		name      string
		args      []string
		wantQuery string
	}{
		{
			name:      "default from metadata",
			args:      []string{"demo", "--quick"},
			wantQuery: "configurationFileFormat=properties",
		},
		{
			name:      "explicit yaml",
			args:      []string{"demo", "--quick", "--config-format", "yaml"},
			wantQuery: "configurationFileFormat=yaml",
		},
		{
			name:      "explicit properties",
			args:      []string{"demo", "--quick", "--config-format", "properties"},
			wantQuery: "configurationFileFormat=properties",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var capturedQuery string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/metadata/client":
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(testMetaJSON))
				case "/starter.zip":
					capturedQuery = r.URL.RawQuery
					w.Header().Set("Content-Type", "application/zip")
					_, _ = w.Write(zipBytes)
				default:
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer srv.Close()

			outDir := filepath.Join(t.TempDir(), "demo")
			args := append(tc.args, "--dir", outDir, "--api-url", srv.URL)
			root := NewRootCmd()
			root.SetArgs(args)

			if err := root.Execute(); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !strings.Contains(capturedQuery, tc.wantQuery) {
				t.Errorf("expected query %q to contain %q", capturedQuery, tc.wantQuery)
			}
		})
	}
}

func TestQuickModeInvalidConfigFormatFails(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(testMetaJSON))
	}))
	defer srv.Close()

	outDir := filepath.Join(t.TempDir(), "bad")
	root := NewRootCmd()
	root.SetArgs([]string{
		"bad",
		"--quick",
		"--config-format", "toml",
		"--dir", outDir,
		"--api-url", srv.URL,
	})

	err := root.Execute()
	wantErr := `unsupported configuration format "toml"; supported formats: properties, yaml`
	if err == nil || !strings.Contains(err.Error(), wantErr) {
		t.Fatalf("expected error containing %q, got %v", wantErr, err)
	}
}
