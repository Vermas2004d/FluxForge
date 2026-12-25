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

	files, scanErrors, err := scanner.Scan(*path)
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

	fmt.Printf("\nTotal files found: %d\n", len(files))
	fmt.Printf("Total errors: %d\n", len(scanErrors))

	if len(scanErrors) > 0 {
		fmt.Fprintln(os.Stderr, "Scan partially completed")
		os.Exit(1)
	}
}
