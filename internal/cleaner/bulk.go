package cleaner

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"metadata-sanitizer/internal/detector"
)

// CleanDirectory recursively cleans all supported files in a directory.
func CleanDirectory(dirPath string) error {
	return filepath.WalkDir(dirPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		fileType := detector.DetectFileType(path)
		var cleanErr error
		opts := CleaningOptions{true, true, true, true} // Bulk defaults to full
		switch fileType {
		case detector.TypeImage:
			fmt.Printf("Cleaning image: %s\n", path)
			cleanErr = CleanImageMetadata(path, opts)
		case detector.TypePDF:
			fmt.Printf("Cleaning PDF: %s\n", path)
			cleanErr = CleanPDFMetadata(path, opts)
		case detector.TypeVideo, detector.TypeAudio:
			fmt.Printf("Cleaning media: %s\n", path)
			cleanErr = CleanMediaMetadata(path, opts)
		case detector.TypeOffice:
			fmt.Printf("Cleaning office: %s\n", path)
			cleanErr = CleanOfficeMetadata(path, opts)
		}

		if cleanErr != nil {
			fmt.Printf("Error cleaning %s: %v\n", path, cleanErr)
		}
		return nil
	})
}
