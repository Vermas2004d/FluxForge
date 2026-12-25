package scanner

import (
	"fmt"
	"github.com/Vermas2004d/fileforge/internal/models"
	"os"
	"path/filepath"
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

func Scan(path string) ([]models.FileInfo, []error, error) {

	var files []models.FileInfo
	var scanErrors []error

	validatedPath, err := validatePath(path)

	if err != nil {
		return nil, nil, err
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

			scanErrors = append(scanErrors, fmt.Errorf("cannot access %s: %w", currentPath, walkErr))
			return nil
		}

		if entry.IsDir() {
			return nil
		}

		info, err := entry.Info()

		if err != nil {

			scanErrors = append(scanErrors, fmt.Errorf("cannot retrieve metadata for %s: %w", currentPath, err))
			return nil
		}

		if !info.Mode().IsRegular() {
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

		files = append(files, file)

		return nil
	})

	return files, scanErrors, err
}
