package main

// just for the testing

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

	files, err := scanner.Scan(*path)
	if err != nil {
		log.Fatal(err)
	}

	for _, file := range files {
		fmt.Println(file)
	}

	fmt.Printf("\nTotal files found: %d\n", len(files))
}
