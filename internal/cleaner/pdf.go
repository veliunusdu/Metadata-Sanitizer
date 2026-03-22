package cleaner

import (
	"fmt"
	"os"
	"github.com/pdfcpu/pdfcpu/pkg/api"
)

// CleanPDFMetadata removes metadata from PDF files using pdfcpu.
func CleanPDFMetadata(filePath string, opts CleaningOptions) error {
	tempPath := filePath + ".tmp_pdf"
	
	isFull := opts.RemoveGPS && opts.RemoveDevice && opts.RemoveTime && opts.RemoveAuthor

	if !isFull && IsExifToolAvailable() {
		return CleanMetadataSelective(filePath, opts)
	}

	// Try pdfcpu OptimizeFile to strip metadata and optimize the PDF
	err := api.OptimizeFile(filePath, tempPath, nil)
	if err != nil {
		// Fallback to exiftool if available
		if IsExifToolAvailable() {
			return CleanMetadataWithExifTool(filePath)
		}
		return fmt.Errorf("pdfcpu copy failed: %v", err)
	}

	// Replace original with cleaned version
	err = os.Remove(filePath)
	if err != nil {
		return err
	}
	return os.Rename(tempPath, filePath)
}
