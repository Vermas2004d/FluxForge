package scanner

import (
	"os"
	"path/filepath"
)

func Scan(path string) ([]string, error) {
	var files []string

	err := filepath.WalkDir(path, func(
		currentPath string,
		entry os.DirEntry,
		err error,
	) error {
		if err != nil {
			return err
		}

		if !entry.IsDir(){
			files = append(files, currentPath)
		}
		return nil
	})
	
	return files, err 

}
