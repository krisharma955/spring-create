package archive

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func createTestZip(t *testing.T, entries []struct {
	name string
	body string
	mode os.FileMode
}) string {
	t.Helper()
	tmpZip, err := os.CreateTemp(t.TempDir(), "test-*.zip")
	if err != nil {
		t.Fatalf("create temp zip: %v", err)
	}
	w := zip.NewWriter(tmpZip)
	for _, e := range entries {
		hdr := &zip.FileHeader{
			Name:   e.name,
			Method: zip.Deflate,
		}
		if e.mode != 0 {
			hdr.SetMode(e.mode)
		}
		f, err := w.CreateHeader(hdr)
		if err != nil {
			t.Fatalf("create zip entry %s: %v", e.name, err)
		}
		if _, err := f.Write([]byte(e.body)); err != nil {
			t.Fatalf("write zip entry %s: %v", e.name, err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close zip writer: %v", err)
	}
	if err := tmpZip.Close(); err != nil {
		t.Fatalf("close zip file: %v", err)
	}
	return tmpZip.Name()
}

func TestExtractZipSuccess(t *testing.T) {
	zipPath := createTestZip(t, []struct {
		name string
		body string
		mode os.FileMode
	}{
		{name: "pom.xml", body: "<project/>", mode: 0644},
		{name: "mvnw", body: "#!/bin/sh\necho hi\n", mode: 0644},
		{name: "src/main/java/App.java", body: "class App {}", mode: 0644},
	})

	dest := filepath.Join(t.TempDir(), "my-api")
	if err := ExtractZip(zipPath, dest, false); err != nil {
		t.Fatalf("ExtractZip failed: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dest, "pom.xml")); err != nil {
		t.Errorf("expected pom.xml to exist: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dest, "src/main/java/App.java")); err != nil {
		t.Errorf("expected App.java to exist: %v", err)
	}
	mvnwInfo, err := os.Stat(filepath.Join(dest, "mvnw"))
	if err != nil {
		t.Fatalf("expected mvnw to exist: %v", err)
	}
	if mvnwInfo.Mode()&0111 == 0 {
		t.Errorf("expected mvnw to be executable, mode=%v", mvnwInfo.Mode())
	}
}

func TestExtractZipRejectsZipSlip(t *testing.T) {
	zipPath := createTestZip(t, []struct {
		name string
		body string
		mode os.FileMode
	}{
		{name: "../../evil.txt", body: "pwned", mode: 0644},
	})

	dest := filepath.Join(t.TempDir(), "safe-dir")
	err := ExtractZip(zipPath, dest, false)
	if err == nil {
		t.Fatal("expected error for zip slip entry, got nil")
	}
	if !strings.Contains(err.Error(), "unsafe archive entry") {
		t.Errorf("unexpected error: %v", err)
	}
	if _, statErr := os.Stat(dest); !os.IsNotExist(statErr) {
		t.Errorf("expected partial destination directory %q to be cleaned up", dest)
	}
}

func TestExtractZipRejectsSymlink(t *testing.T) {
	zipPath := createTestZip(t, []struct {
		name string
		body string
		mode os.FileMode
	}{
		{name: "link", body: "/etc/passwd", mode: os.ModeSymlink | 0777},
	})

	dest := filepath.Join(t.TempDir(), "sym-dir")
	err := ExtractZip(zipPath, dest, false)
	if err == nil {
		t.Fatal("expected error for symlink entry, got nil")
	}
	if !strings.Contains(err.Error(), "symlinks are not allowed") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestExtractZipProtectsExistingDirectory(t *testing.T) {
	zipPath := createTestZip(t, []struct {
		name string
		body string
		mode os.FileMode
	}{
		{name: "pom.xml", body: "<project/>", mode: 0644},
	})

	dest := filepath.Join(t.TempDir(), "existing")
	if err := os.MkdirAll(dest, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dest, "keep.txt"), []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := ExtractZip(zipPath, dest, false); err == nil {
		t.Fatal("expected error when destination is non-empty and force=false")
	}

	if err := ExtractZip(zipPath, dest, true); err != nil {
		t.Fatalf("expected force=true to succeed, got: %v", err)
	}
}
