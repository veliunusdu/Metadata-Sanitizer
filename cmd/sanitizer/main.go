package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"metadata-sanitizer/internal/cleaner"
	"metadata-sanitizer/internal/detector"
)

func main() {
	filePath := flag.String("file", "", "Path to a single file to sanitize")
	dirPath := flag.String("dir", "", "Path to a directory for bulk sanitization")
	flag.Parse()

	if *filePath == "" && *dirPath == "" {
		fmt.Println("Usage:")
		fmt.Println("  sanitizer -file <path>")
		fmt.Println("  sanitizer -dir <path>")
		os.Exit(1)
	}

	if *dirPath != "" {
		fmt.Printf("Bulk cleaning directory: %s\n", *dirPath)
		err := cleaner.CleanDirectory(*dirPath)
		if err != nil {
			log.Fatalf("Bulk cleaning failed: %v", err)
		}
		fmt.Println("Bulk cleaning completed.")
		return
	}

	// Single file cleaning
	fileType := detector.DetectFileType(*filePath)
	fmt.Printf("Detected File Type: %s\n", fileType)

	if fileType == detector.TypeOther {
		log.Fatalf("Unsupported file type: %s", *filePath)
	}

	// CLI defaults to full cleaning
	opts := cleaner.CleaningOptions{true, true, true, true}

	var err error
	switch fileType {
	case detector.TypeImage:
		err = cleaner.CleanImageMetadata(*filePath, opts)
	case detector.TypePDF:
		err = cleaner.CleanPDFMetadata(*filePath, opts)
	case detector.TypeVideo, detector.TypeAudio:
		err = cleaner.CleanMediaMetadata(*filePath, opts)
	case detector.TypeOffice:
		err = cleaner.CleanOfficeMetadata(*filePath, opts)
	}

	if err != nil {
		log.Fatalf("Failed to sanitize metadata: %v", err)
	}

	fmt.Printf("Successfully sanitized: %s\n", *filePath)
}
