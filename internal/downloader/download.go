package downloader

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/krisharma955/spring-create/internal/generator"
)

// MaxDownloadSize limits the downloaded ZIP to 100 MB.
const MaxDownloadSize int64 = 100 * 1024 * 1024

// DownloadProject streams the generated Spring Boot project ZIP to a temporary file
// and returns the temp file path. The caller is responsible for removing the temp file.
func DownloadProject(ctx context.Context, client *generator.InitializrClient, cfg *generator.ProjectConfig) (string, error) {
	if client == nil {
		return "", fmt.Errorf("initializr client is required")
	}

	resp, err := client.GenerateProject(ctx, cfg)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	tmpFile, err := os.CreateTemp("", "spring-create-*.zip")
	if err != nil {
		return "", fmt.Errorf("creating temporary file: %w", err)
	}
	tmpPath := tmpFile.Name()

	cleanup := func() {
		_ = tmpFile.Close()
		_ = os.Remove(tmpPath)
	}

	// Stream with size limit (+1 byte to detect overflow)
	limited := io.LimitReader(resp.Body, MaxDownloadSize+1)
	written, err := io.Copy(tmpFile, limited)
	if err != nil {
		cleanup()
		return "", fmt.Errorf("downloading project archive: %w", err)
	}
	if written > MaxDownloadSize {
		cleanup()
		return "", fmt.Errorf("downloaded archive exceeds maximum allowed size (%d bytes)", MaxDownloadSize)
	}
	if written == 0 {
		cleanup()
		return "", fmt.Errorf("downloaded archive is empty")
	}

	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return "", fmt.Errorf("closing temporary file: %w", err)
	}

	return tmpPath, nil
}
