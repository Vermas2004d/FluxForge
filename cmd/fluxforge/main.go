package main

import (
	"flag"
	"fmt"
	"os"

	"log"

	"github.com/Vermas2004d/fileforge/internal/scanner"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] != "scan" {
		log.Fatal("Usage: fluxforge scan --path <directory>")
	}

	scanCmd := flag.NewFlagSet("scan", flag.ExitOnError)
	path := scanCmd.String("path", "", "Directory to scan")

	err := scanCmd.Parse(os.Args[2:])
	if err != nil {
		log.Fatal(err)
	}

	if *path == "" {
		log.Fatal("Please provide a directory path")
	}

	files, result, scanErrors, err := scanner.Scan(*path)
	if err != nil {
		log.Fatal(err)
	}

	for _, file := range files {
		fmt.Printf("Name: %s\n", file.Name)
		fmt.Printf("Path: %s\n", file.Path)
		fmt.Printf("Size: %d bytes\n", file.Size)
		fmt.Printf("Extension: %s\n", file.Extension)
		fmt.Printf("Modified At: %v\n", file.ModifiedAt)
		fmt.Printf("Permissions: %s\n", file.Permissions)
		fmt.Printf("File Type: %s\n", file.FileType)
		fmt.Println("-------------------------")
	}

	for _, scanErr := range scanErrors {
		fmt.Fprintf(os.Stderr, "[WARNING] %v\n", scanErr)
	}

	fmt.Println("\n========== SCAN SUMMARY ==========")

	fmt.Printf("Total Files: %d\n", result.TotalFiles)
	fmt.Printf("Total Directories: %d\n", result.TotalDirectories)
	fmt.Printf("Total Size: %d bytes\n", result.TotalBytes)
	fmt.Printf("Total Errors: %d\n", result.TotalErrors)
	fmt.Printf("Skipped Entries: %d\n", result.SkippedEntries)
	fmt.Printf("Duration: %s\n", result.Duration)

	if result.Duration.Seconds() > 0 {
		throughput := float64(result.TotalFiles) /
			result.Duration.Seconds()

		fmt.Printf("Files Per Second: %.2f\n", throughput)
	}

	fmt.Println("==================================")

	if result.TotalErrors > 0 {
		fmt.Fprintln(os.Stderr, "Scan partially completed")
		os.Exit(1)
	}
}
