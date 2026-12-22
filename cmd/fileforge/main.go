package main

import (
	"flag"
	"fmt"

	"log"

	"github.com/Vermas2004d/fileforge/internal/scanner"
)

func main() {
	scanCmd := flag.NewFlagSet("scan", flag.ExitOnError)
	path := scanCmd.String("path", "", "Directory to scan")

	if len(flag.Args()) == 0 || flag.Args()[0] != "scan" {
		log.Fatal("Usage: fluxforge scan --path <directory>")
	}

	scanCmd.Parse(flag.Args()[1:])

	if *path == "" {
		log.Fatal("Please provide a directory path")
	}

	files, err := scanner.Scan(*path)
	if err != nil {
		log.Fatal(err)
	}

	for _, file := range files {
		fmt.Println(file) 
	}

	fmt.Printf("\nTotal files found: %d\n", len(files))
}

