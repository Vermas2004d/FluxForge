package scanner

// Step-1: import the required packages
import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// step-2: Create a temporary directory
func BenchmarkScan100(b *testing.B) {
	dir := b.TempDir()

	// step-3: Create 100 sample files
	for i := 0; i < 100; i++ {

		path := filepath.Join(
			dir,
			fmt.Sprintf("file-%d.txt", i),
		)

		err := os.WriteFile(path, []byte("test data"), 0644)

		if err != nil {
			b.Fatal(err)
		}

	}

	// Step-4: Enable memory allocation reporting
	b.ReportAllocs() // We want to measure how much heap memory our scanner allocates during each execution.

	// Step-5: reset the benchmark timer
	b.ResetTimer() // creating 100 fils also consumes time. we do'nt want to include that time in our scanning benchmark.

	// Step-6: Execute the scanner repeatedly

	for i := 0; i < b.N; i++ {

		result, err := Scan(dir, nil, nil)

		if err != nil {
			b.Fatal(err)
		}

		if result.TotalFiles != 100 {
			b.Fatalf("expected 100 files, got %d", result.TotalFiles)
		}

		if result.TotalErrors != 0 {
			b.Fatalf("unexpected scan errors: %d", result.TotalErrors)
		}
	}

}

func BenchmarkScan1000(b *testing.B) {

	// step-1: Creating the temporary dir
	dir := b.TempDir()

	//step-2: Creating the 1000 sample files
	for i := 0; i < 1000; i++ {

		path := filepath.Join(
			dir,
			fmt.Sprintf("file-%d.txt", i),
		)

		err := os.WriteFile(path, []byte("testdata"), 0644)

		if err != nil {
			b.Fatal(err)
		}
	}

	// Step-3: Enable memory allocation reporting
	b.ReportAllocs() // We want to measure how much heap memory our scanner allocates during each execution.

	//Step-4: reset the benchmark timer
	b.ResetTimer() // creating 1000 files also consumes time. we do'nt want to include that time in our scanning benchmark.

	// step-5: Execute the scanner repeatedly

	for i := 0; i < b.N; i++ {

		result, err := Scan(dir, nil, nil)

		if err != nil {
			b.Fatal(err)
		}

		if result.TotalFiles != 1000 {
			b.Fatalf("expected 1000 files, got %d", result.TotalFiles)
		}

		if result.TotalErrors != 0 {
			b.Fatalf("unexpected scan errors: %d",
				result.TotalErrors)
		}

	}

}

func BenchmarkScan10000(b *testing.B) {
	//Step-1: creating temp dir
	dir := b.TempDir()

	// Step-2: creating the temp files

	for i := 0; i < 10000; i++ {
		path := filepath.Join(
			dir,
			fmt.Sprintf("file-%d.txt", i),
		)

		err := os.WriteFile(path, []byte("testdata"), 0644)

		if err != nil {
			b.Fatal(err)
		}
	}

	// Step-3: Enable memory allocation reporting
	b.ReportAllocs() // We want to measure how much heap memory our scanner allocates during each execution.

	//Step-4: reset the benchmark timer
	b.ResetTimer() // creating 10000 files also consumes time. we do'nt want to include that time in our scanning benchmark.

	// step-5: Execute the scanner repeatedly
	for i := 0; i < b.N; i++ {

		result, err := Scan(dir, nil, nil)

		if err != nil {
			b.Fatal(err)
		}

		if result.TotalFiles != 10000 {
			b.Fatalf("expected 1000 files, got %d", result.TotalFiles)
		}

		if result.TotalErrors != 0 {
			b.Fatalf("unexpected scan errors: %d",
				result.TotalErrors)
		}

	}
}

func BenchmarkScan100000(b *testing.B) {
	//step-1: Creating the temporary directory
	dir := b.TempDir()

	//step-2: Creating the temporary files

	for i := 0; i < 100000; i++ {
		path := filepath.Join(
			dir,
			fmt.Sprintf("file-%d.txt", i),
		)

		err := os.WriteFile(
			path,
			[]byte("testdata"),
			0644,
		)

		if err != nil {
			b.Fatal(err)
		}
	}

	// Step-3: Enable memory allocation reporting
	b.ReportAllocs() // We want to measure how much heap memory our scanner allocates during each execution.

	//Step-4: reset the benchmark timer
	b.ResetTimer() // creating 100000 files also consumes time. we do'nt want to include that time in our scanning benchmark.

	// step-5: Execute the scanner repeatedly

	for i := 0; i< b.N; i++ {
		result, err := Scan(dir, nil, nil)

		if err != nil {
			b.Fatal(err)
		}

		if result.TotalFiles != 100000 {
			b.Fatalf("expected 1000 files, got %d", result.TotalFiles)
		}

		if result.TotalErrors != 0 {
			b.Fatalf("unexpected scan errors: %d",
				result.TotalErrors)
		}
	}

}
