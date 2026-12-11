package downloader

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/krisharma955/spring-create/internal/generator"
)

func TestDownloadProjectSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/zip")
		_, _ = w.Write([]byte("PK\x03\x04testzipcontent"))
	}))
	defer srv.Close()

	client := generator.NewClient(srv.URL, 5*time.Second)
	path, err := DownloadProject(context.Background(), client, &generator.ProjectConfig{Name: "demo"})
	if err != nil {
		t.Fatalf("DownloadProject failed: %v", err)
	}
	defer os.Remove(path)

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading downloaded file: %v", err)
	}
	if string(data) != "PK\x03\x04testzipcontent" {
		t.Errorf("unexpected file content: %q", string(data))
	}
}

func TestDownloadProjectEmptyError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := generator.NewClient(srv.URL, 5*time.Second)
	_, err := DownloadProject(context.Background(), client, &generator.ProjectConfig{Name: "demo"})
	if err == nil {
		t.Fatal("expected error for empty download, got nil")
	}
}
