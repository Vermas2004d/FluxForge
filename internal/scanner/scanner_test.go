package scanner

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/Vermas2004d/fileforge/internal/models"
)

func TestScanNestedDirectory(t *testing.T) {
	dir := t.TempDir()

	nested := filepath.Join(dir, "nested")

	if err := os.Mkdir(nested, 0755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		filepath.Join(dir, "file1.txt"),
		[]byte("Hello"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		filepath.Join(nested, "file2.txt"),
		[]byte("World"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	result, err := Scan(dir, nil, nil)

	if err != nil {
		t.Fatal(err)
	}

	if result.TotalFiles != 2 {
		t.Errorf("expected 2 files, got %d", result.TotalFiles)
	}

	if result.TotalDirectories != 2 {
		t.Errorf("expected 2 directories, got %d", result.TotalDirectories)
	}

	if result.TotalBytes != 10 {
		t.Errorf("expected 10 bytes, got %d", result.TotalBytes)
	}

}

func TestScanEmptyDirectory(t *testing.T) {
	dir := t.TempDir()

	result, err := Scan(dir, nil, nil)

	if err != nil {
		t.Fatal(err)
	}

	if result.TotalFiles != 0 {
		t.Errorf("expected 0 files, got %d", result.TotalFiles)
	}

	if result.TotalDirectories != 1 {
		t.Errorf("expected 1 directory, got %d", result.TotalDirectories)
	}
}

func TestScanInvalidPath(t *testing.T) {
	path := filepath.Join(
		t.TempDir(),
		"nonexistent",
	)

	_, err := Scan(path, nil, nil)

	if err == nil {
		t.Fatal("expected an error for invslidf path")
	}
}

func TestScanMetadata(t *testing.T) {
	dir := t.TempDir()

	path := filepath.Join(dir, "sample.txt")

	if err := os.WriteFile(
		path,
		[]byte("FluxForge"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	var captured models.FileInfo

	result, err := Scan(
		dir,
		func(file models.FileInfo) error {
			captured = file
			return nil
		},
		nil,
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.TotalFiles != 1 {
		t.Fatalf("expected 1 file, got %d", result.TotalFiles)
	}

	if captured.Name != "sample.txt" {
		t.Errorf("incorrect file name: %s", captured.Name)
	}

	if captured.Extension != ".txt" {
		t.Errorf("incorrect extension: %s", captured.Extension)
	}

	if captured.FileType != "regular" {
		t.Errorf("incorrect file type: %s", captured.FileType)
	}
}

func TestScanMultipleBatches(t *testing.T) {
	dir := t.TempDir()

	const totalFiles = 300

	for i := 0; i < totalFiles; i++ {
		path := filepath.Join(
			dir,
			fmt.Sprintf("file-%d.txt", i),
		)

		if err := os.WriteFile(
			path,
			[]byte("test"),
			0644,
		); err != nil {
			t.Fatal(err)
		}
	}

	seen := make(map[string]bool)

	result, err := Scan(
		dir,
		func(file models.FileInfo) error {

			if seen[file.Path] {
				t.Errorf("duplicate discovery: %s", file.Path)
			}

			seen[file.Path] = true

			return nil
		},
		nil,
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.TotalFiles != result.TotalFiles {
		t.Errorf("expected %d files, got %d", totalFiles, result.TotalFiles)
	}

	if len(seen) != totalFiles {
		t.Errorf("expected %d unique paths, got %d", totalFiles, len(seen))
	}

	if result.TotalBytes != result.TotalFiles*4 {
		t.Errorf("expected %d unique paths, got %d", result.TotalBytes)
	}
}

func TestScanCallbackFailure(t *testing.T) {
	dir := t.TempDir()

	if err := os.WriteFile(
		filepath.Join(dir, "sample.txt"),
		[]byte("test"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	expectedErr := errors.New("processing failed")

	_, err := Scan(
		dir,
		func(file models.FileInfo) error {
			return expectedErr
		},
		nil,
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected callback error, got %v", err)
	}
}
