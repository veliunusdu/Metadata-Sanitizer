package cleaner

import (
	"archive/zip"
	"io"
	"os"
	"strings"
)

// CleanOfficeMetadata removes metadata from DOCX, XLSX, and PPTX files.
func CleanOfficeMetadata(filePath string, opts CleaningOptions) error {
	tempPath := filePath + ".tmp_office"
	
	r, err := zip.OpenReader(filePath)
	if err != nil {
		return err
	}
	defer r.Close()

	out, err := os.Create(tempPath)
	if err != nil {
		return err
	}
	defer out.Close()

	w := zip.NewWriter(out)
	defer w.Close()

	for _, f := range r.File {
		// Skip or strip sensitive XML files
		// docProps/core.xml contains Author, Created, Modified dates, etc.
		// docProps/app.xml contains Application version, Company name, etc.
		if strings.HasPrefix(f.Name, "docProps/") {
			continue // Simply skipping these files removes most sensitive metadata
		}

		rc, err := f.Open()
		if err != nil {
			return err
		}

		fw, err := w.Create(f.Name)
		if err != nil {
			rc.Close()
			return err
		}

		_, err = io.Copy(fw, rc)
		rc.Close()
		if err != nil {
			return err
		}
	}

	w.Close()
	r.Close()

	// Replace original
	err = os.Remove(filePath)
	if err != nil {
		return err
	}
	return os.Rename(tempPath, filePath)
}
