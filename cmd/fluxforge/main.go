package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/Vermas2004d/fileforge/internal/models"
	"github.com/Vermas2004d/fileforge/internal/scanner"
)



func main() {

	if len(os.Args) < 2 || os.Args[1] != "scan" {
		log.Fatal("Usage: fluxforge scan --path <directory> [--summary-only]")
	}

	scanCmd := flag.NewFlagSet("scan", flag.ExitOnError)
	path := scanCmd.String("path", "", "Directory to scan")

	summaryOnly := scanCmd.Bool(
		"summary-only",
		false,
		"Display only the scan summary",
	)

	err := scanCmd.Parse(os.Args[2:])
	if err != nil {
		log.Fatal(err)
	}

	if *path == "" {
		log.Fatal("Please provide a directory path")
	}

	// Callback-based scanning
	result, err := scanner.Scan(
		*path,

		func(file models.FileInfo) error {

			if *summaryOnly {
				return nil 
			}

			_, err := fmt.Fprintf(os.Stdout,
				"Name: %s\n"+
					"Path: %s\n"+
					"Size: %d bytes\n"+
					"Extension: %s\n"+
					"Modified At: %v\n"+
					"Permissions: %s\n"+
					"File Type: %s\n"+
					"-------------------------\n",
				file.Name,
				file.Path,
				file.Size,
				file.Extension,
				file.ModifiedAt,
				file.Permissions,
				file.FileType,
			)

			return err
		},

		func(scanErr error) {
			fmt.Fprintf(os.Stderr, "[WARNING] %v\n", scanErr)
		},
	)

	if err != nil {
		log.Fatal(err)
	}

	// Scan summary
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
