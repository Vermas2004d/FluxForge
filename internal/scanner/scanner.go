package scanner

import (
	"os"
	"path/filepath"

	"github.com/Vermas2004d/fileforge/internal/models"
)

func Scan(path string) ([]models.FileInfo, error) {
	var files []models.FileInfo

	err := filepath.WalkDir(path, func(
		currentPath string,
		entry os.DirEntry,
		err error,
	) error {
		if err != nil {
			return err
		}

		if entry.IsDir() {
			return nil
		}

		info, err := entry.Info()

		if err != nil {
			return err
		}

		if !info.Mode().IsRegular() {
			return nil
		}

		file := models.FileInfo{
			Path:       currentPath,
			Name:       info.Name(),
			Size:       info.Size(),
			Extension:  filepath.Ext(info.Name()),
			ModifiedAt: info.ModTime(),
		}

		files = append(files, file)

		return nil
	})

	return files, err
}
