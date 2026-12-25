package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Vermas2004d/fileforge/internal/models"
)

func validatePath(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("directory path cannot be empty")
	}

	absolutePath, err := filepath.Abs(path)

	if err != nil {
		return "", fmt.Errorf("invalid path: %w", err)
	}

	info, err := os.Lstat(absolutePath)

	if err != nil {
		return "", fmt.Errorf("cannot access path: %w", err)
	}

	if !info.IsDir() {
		return "", fmt.Errorf(
			"path must be a directory: %s",
			absolutePath,
		)
	}

	return absolutePath, nil

}

func Scan(path string, onFile func(models.FileInfo) error, onError func(error)) (models.ScanResult, error) {

	startTime := time.Now()

	var result models.ScanResult

	validatedPath, err := validatePath(path)

	if err != nil {
		result.Duration = time.Since(startTime)
		return result, err
	}

	err = filepath.WalkDir(validatedPath, func(
		currentPath string,
		entry os.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil {

			if currentPath == validatedPath {
				return walkErr
			}

			result.TotalErrors++

			if onError != nil {
				onError(fmt.Errorf("cannot access %s: %w", currentPath, walkErr))
			}

			return nil
		}

		if entry.IsDir() {
			result.TotalDirectories++
			return nil
		}

		info, err := entry.Info()

		if err != nil {

			result.TotalErrors++

			if onError != nil {
				onError(fmt.Errorf("cannot retrieve metadata for %s: %w", currentPath, err))
			}
			return nil
		}

		if !info.Mode().IsRegular() {
			result.SkippedEntries++
			return nil
		}

		file := models.FileInfo{
			Path:        currentPath,
			Name:        info.Name(),
			Size:        info.Size(),
			Extension:   filepath.Ext(info.Name()),
			Permissions: info.Mode().Perm().String(),
			FileType:    "regular",
			ModifiedAt:  info.ModTime(),
		}

		if onFile != nil {
			if err := onFile(file); err != nil {
				return fmt.Errorf(
					"cannot process %s: %w",
					currentPath,
					err,
				)
			}
		}

		result.TotalFiles++
		result.TotalBytes += info.Size()

		return nil
	})

	result.Duration = time.Since(startTime)

	return result, err
}
