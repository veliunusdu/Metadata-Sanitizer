package cleaner

import (
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"

	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	"github.com/rwcarlsen/goexif/exif"
)

// CleanImageMetadata removes metadata from image files by re-encoding them (full) or using ExifTool (selective).
func CleanImageMetadata(filePath string, opts CleaningOptions) error {
	// If all are selected, or selective cleaning is not requested, use full re-encode (it's more thorough)
	isFull := opts.RemoveGPS && opts.RemoveDevice && opts.RemoveTime && opts.RemoveAuthor
	
	if isFull || !IsExifToolAvailable() {
		return cleanFullNative(filePath)
	}

	// Use selective ExifTool cleaning
	return CleanMetadataSelective(filePath, opts)
}

func cleanFullNative(filePath string) error {
	ext := filepath.Ext(filePath)
	tempPath := filePath + ".tmp_img"

	var err error
	switch ext {
	case ".jpg", ".jpeg":
		err = CleanJPEG(filePath, tempPath)
	case ".png":
		err = CleanPNG(filePath, tempPath)
	default:
		// Fallback for other images if exiftool is available
		if IsExifToolAvailable() {
			return CleanMetadataWithExifTool(filePath)
		}
		return fmt.Errorf("unsupported image format for native cleaning: %s", ext)
	}

	if err != nil {
		return err
	}

	// Replace original with cleaned version
	err = os.Remove(filePath)
	if err != nil {
		return err
	}
	return os.Rename(tempPath, filePath)
}

// CleanJPEG removes EXIF from JPEG by decoding and re-encoding.
func CleanJPEG(inputPath, outputPath string) error {
	f, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer f.Close()

	// Optional: read EXIF
	_, err = exif.Decode(f)
	if err != nil {
		// Just logging or ignoring is fine if we just want to clean
	}
	
	// Rewind
	f.Seek(0, 0)

	// Decode
	img, _, err := image.Decode(f)
	if err != nil {
		return err
	}

	// Save (EXIF is lost during re-encoding)
	out, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer out.Close()

	return jpeg.Encode(out, img, nil)
}

// CleanPNG removes metadata from PNG by decoding and re-encoding.
func CleanPNG(inputPath, outputPath string) error {
	f, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return err
	}

	out, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer out.Close()

	return png.Encode(out, img)
}
