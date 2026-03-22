package detector

import (
	"os"
	"github.com/h2non/filetype"
)

// FileType represents the detected type of a file
type FileType string

const (
	TypeImage  FileType = "image"
	TypePDF    FileType = "pdf"
	TypeVideo  FileType = "video"
	TypeAudio  FileType = "audio"
	TypeOffice FileType = "office"
	TypeOther  FileType = "other"
)

// DetectFileType returns the FileType of the given filename based on its content
func DetectFileType(filepath string) FileType {
	file, err := os.Open(filepath)
	if err != nil {
		return TypeOther
	}
	defer file.Close()

	// We only need the first 261 bytes for type detection
	head := make([]byte, 261)
	file.Read(head)

	if filetype.IsImage(head) {
		return TypeImage
	}
	if filetype.IsVideo(head) {
		return TypeVideo
	}
	if filetype.IsAudio(head) {
		return TypeAudio
	}

	kind, _ := filetype.Match(head)
	
	// Check PDF
	if kind.Extension == "pdf" {
		return TypePDF
	}

	// Check Office (DOCX, XLSX, PPTX are technically ZIPs)
	officeExtensions := map[string]bool{
		"docx": true,
		"xlsx": true,
		"pptx": true,
	}
	if officeExtensions[kind.Extension] {
		return TypeOffice
	}

	return TypeOther
}
