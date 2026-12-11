package archive

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	// MaxExtractSize limits total uncompressed bytes to 200 MB (zip-bomb protection).
	MaxExtractSize int64 = 200 * 1024 * 1024
	// MaxFiles limits the number of entries in an archive.
	MaxFiles = 10000
)

// ExtractZip safely extracts zipPath into destDir with ZIP Slip, symlink, and size-limit protection.
// If force is false and destDir already exists and is non-empty, ExtractZip returns an error.
// On failure during extraction, newly created destination files are cleaned up.
func ExtractZip(zipPath, destDir string, force bool) error {
	if zipPath == "" || destDir == "" {
		return fmt.Errorf("zip path and destination directory are required")
	}

	absDest, err := filepath.Abs(destDir)
	if err != nil {
		return fmt.Errorf("resolving destination path: %w", err)
	}

	destExisted := false
	info, err := os.Stat(absDest)
	if err == nil {
		if !info.IsDir() {
			return fmt.Errorf("destination %q exists and is not a directory", destDir)
		}
		destExisted = true
		entries, readErr := os.ReadDir(absDest)
		if readErr != nil {
			return fmt.Errorf("reading destination directory %q: %w", destDir, readErr)
		}
		if len(entries) > 0 && !force {
			return fmt.Errorf("destination directory %q already exists and is not empty (use --force to overwrite)", destDir)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("checking destination directory %q: %w", destDir, err)
	}

	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("opening zip archive: %w", err)
	}
	defer reader.Close()

	if len(reader.File) > MaxFiles {
		return fmt.Errorf("archive contains too many entries (%d > %d)", len(reader.File), MaxFiles)
	}

	if !destExisted {
		if err := os.MkdirAll(absDest, 0755); err != nil {
			return fmt.Errorf("creating destination directory %q: %w", destDir, err)
		}
	}

	// Clean up partial extraction if we created the directory
	cleanupOnErr := func() {
		if !destExisted {
			_ = os.RemoveAll(absDest)
		}
	}

	var totalWritten int64
	for _, f := range reader.File {
		// Reject symlinks
		if f.Mode()&os.ModeSymlink != 0 {
			cleanupOnErr()
			return fmt.Errorf("unsafe archive entry %q: symlinks are not allowed", f.Name)
		}

		targetPath, err := sanitizeZipPath(absDest, f.Name)
		if err != nil {
			cleanupOnErr()
			return err
		}

		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(targetPath, 0755); err != nil {
				cleanupOnErr()
				return fmt.Errorf("creating directory %q: %w", targetPath, err)
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
			cleanupOnErr()
			return fmt.Errorf("creating parent directory for %q: %w", targetPath, err)
		}

		// Prevent overwriting existing files unless force is true
		if !force {
			if _, statErr := os.Stat(targetPath); statErr == nil {
				cleanupOnErr()
				return fmt.Errorf("file %q already exists (use --force to overwrite)", targetPath)
			}
		}

		written, err := extractFile(f, targetPath, MaxExtractSize-totalWritten)
		if err != nil {
			cleanupOnErr()
			return err
		}
		totalWritten += written
		if totalWritten > MaxExtractSize {
			cleanupOnErr()
			return fmt.Errorf("extracted archive exceeds maximum allowed size (%d bytes)", MaxExtractSize)
		}
	}

	return nil
}

// sanitizeZipPath validates that an archive entry path stays strictly inside absDest.
func sanitizeZipPath(absDest, entryName string) (string, error) {
	if entryName == "" {
		return "", fmt.Errorf("unsafe archive entry: empty path")
	}
	// Reject Windows-style backslashes or absolute paths
	if filepath.IsAbs(entryName) || strings.HasPrefix(entryName, "/") || strings.HasPrefix(entryName, "\\") {
		return "", fmt.Errorf("unsafe archive entry %q: absolute path not allowed", entryName)
	}
	if len(entryName) >= 2 && entryName[1] == ':' {
		return "", fmt.Errorf("unsafe archive entry %q: drive path not allowed", entryName)
	}

	cleanEntry := filepath.Clean(filepath.FromSlash(entryName))
	if cleanEntry == ".." || strings.HasPrefix(cleanEntry, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("unsafe archive entry %q: path traversal detected", entryName)
	}

	targetPath := filepath.Join(absDest, cleanEntry)
	rel, err := filepath.Rel(absDest, targetPath)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("unsafe archive entry %q: escapes destination directory", entryName)
	}

	return targetPath, nil
}

func extractFile(f *zip.File, targetPath string, remainingBudget int64) (int64, error) {
	rc, err := f.Open()
	if err != nil {
		return 0, fmt.Errorf("opening archive entry %q: %w", f.Name, err)
	}
	defer rc.Close()

	mode := f.Mode() & 0777
	if mode == 0 {
		mode = 0644
	}
	// Preserve executable bit for wrapper scripts
	base := filepath.Base(targetPath)
	if base == "mvnw" || base == "gradlew" {
		mode |= 0755
	}

	outFile, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return 0, fmt.Errorf("creating file %q: %w", targetPath, err)
	}
	defer outFile.Close()

	limited := io.LimitReader(rc, remainingBudget+1)
	written, err := io.Copy(outFile, limited)
	if err != nil {
		return 0, fmt.Errorf("writing file %q: %w", targetPath, err)
	}
	if written > remainingBudget {
		return written, fmt.Errorf("extracted archive exceeds maximum allowed size (%d bytes)", MaxExtractSize)
	}

	return written, nil
}
