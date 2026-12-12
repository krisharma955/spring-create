package cmd

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/krisharma955/spring-create/internal/archive"
	"github.com/krisharma955/spring-create/internal/downloader"
	"github.com/krisharma955/spring-create/internal/generator"
)

func TestIntegrationInitializrUnavailable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"message":"Service temporarily unavailable"}`))
	}))
	defer srv.Close()

	root := NewRootCmd()
	root.SetArgs([]string{"subnet", "--quick", "--dir", filepath.Join(t.TempDir(), "subnet"), "--api-url", srv.URL})
	err := root.Execute()
	if err == nil {
		t.Fatal("expected error when Initializr returns 503")
	}
	if !strings.Contains(err.Error(), "503") {
		t.Errorf("expected HTTP 503 in error, got: %v", err)
	}
}

func TestIntegrationNetworkTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := generator.NewClient(srv.URL, 50*time.Millisecond)
	_, err := client.FetchMetadata(context.Background())
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
}

func TestIntegrationInvalidZipResponseAndCleanup(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/metadata/client":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(testMetaJSON))
		case "/starter.zip":
			w.Header().Set("Content-Type", "application/zip")
			_, _ = w.Write([]byte("not-a-valid-zip-file"))
		}
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "corrupt-proj")
	root := NewRootCmd()
	root.SetArgs([]string{"corrupt-proj", "--quick", "--dir", dest, "--api-url", srv.URL})
	err := root.Execute()
	if err == nil {
		t.Fatal("expected error for invalid ZIP response")
	}
	if _, statErr := os.Stat(dest); !os.IsNotExist(statErr) {
		t.Errorf("expected destination %q not to exist after invalid ZIP", dest)
	}
}

func TestIntegrationExistingDirectoryProtected(t *testing.T) {
	zipBytes := makeFakeZipBytes(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/metadata/client":
			_, _ = w.Write([]byte(testMetaJSON))
		case "/starter.zip":
			_, _ = w.Write(zipBytes)
		}
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "existing-proj")
	if err := os.MkdirAll(dest, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dest, "README.md"), []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}

	root := NewRootCmd()
	root.SetArgs([]string{"existing-proj", "--quick", "--dir", dest, "--api-url", srv.URL})
	if err := root.Execute(); err == nil {
		t.Fatal("expected error when destination directory is non-empty without --force")
	}
}

func TestIntegrationMaliciousZipCleanup(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	f, _ := zw.Create("good.txt")
	_, _ = f.Write([]byte("ok"))
	bad, _ := zw.Create("../escape.txt")
	_, _ = bad.Write([]byte("evil"))
	_ = zw.Close()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/metadata/client":
			_, _ = w.Write([]byte(testMetaJSON))
		case "/starter.zip":
			_, _ = w.Write(buf.Bytes())
		}
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "malicious")
	root := NewRootCmd()
	root.SetArgs([]string{"malicious", "--quick", "--dir", dest, "--api-url", srv.URL})
	err := root.Execute()
	if err == nil {
		t.Fatal("expected error for malicious zip entry")
	}
	if _, statErr := os.Stat(dest); !os.IsNotExist(statErr) {
		t.Errorf("expected partial extraction %q to be cleaned up", dest)
	}
}

func TestIntegrationInterruptedDownload(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "10000")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("partial"))
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
		// Close connection abruptly by hijacking if supported
		if hj, ok := w.(http.Hijacker); ok {
			conn, _, err := hj.Hijack()
			if err == nil {
				_ = conn.Close()
			}
		}
	}))
	defer srv.Close()

	client := generator.NewClient(srv.URL, 2*time.Second)
	zipPath, err := downloader.DownloadProject(context.Background(), client, &generator.ProjectConfig{Name: "demo"})
	if err == nil {
		_ = os.Remove(zipPath)
		// If HTTP/1.1 didn't hijack, verify ExtractZip still rejects truncated archive
		if extractErr := archive.ExtractZip(zipPath, filepath.Join(t.TempDir(), "out"), false); extractErr == nil {
			t.Fatal("expected interrupted download to fail")
		}
	}
}

func TestIntegrationConfigurationFileFormats(t *testing.T) {
	makeZipWithConfig := func(t *testing.T, configFilename string) []byte {
		t.Helper()
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		pom, err := zw.Create("pom.xml")
		if err != nil {
			t.Fatal(err)
		}
		_, _ = pom.Write([]byte("<project/>"))
		cfgFile, err := zw.Create(filepath.Join("src", "main", "resources", configFilename))
		if err != nil {
			t.Fatal(err)
		}
		_, _ = cfgFile.Write([]byte("spring.application.name=demo\n"))
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}

	cases := []struct {
		format       string
		expectedFile string
	}{
		{format: "properties", expectedFile: "application.properties"},
		{format: "yaml", expectedFile: "application.yml"},
	}

	for _, tc := range cases {
		t.Run(tc.format, func(t *testing.T) {
			var capturedFormat string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/metadata/client":
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(testMetaJSON))
				case "/starter.zip":
					capturedFormat = r.URL.Query().Get("configurationFileFormat")
					filename := "application.properties"
					if capturedFormat == "yaml" {
						filename = "application.yml"
					}
					w.Header().Set("Content-Type", "application/zip")
					_, _ = w.Write(makeZipWithConfig(t, filename))
				default:
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer srv.Close()

			dest := filepath.Join(t.TempDir(), "proj-"+tc.format)
			root := NewRootCmd()
			root.SetArgs([]string{
				"proj-" + tc.format,
				"--quick",
				"--config-format", tc.format,
				"--dir", dest,
				"--api-url", srv.URL,
			})
			if err := root.Execute(); err != nil {
				t.Fatalf("Execute failed: %v", err)
			}

			if capturedFormat != tc.format {
				t.Errorf("expected outgoing query configurationFileFormat=%q, got %q", tc.format, capturedFormat)
			}
			configPath := filepath.Join(dest, "src", "main", "resources", tc.expectedFile)
			if _, err := os.Stat(configPath); err != nil {
				t.Errorf("expected extracted config file at %s: %v", configPath, err)
			}
		})
	}
}
