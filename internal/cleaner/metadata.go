package cleaner

import (
	"os"
	"github.com/rwcarlsen/goexif/exif"
	"github.com/rwcarlsen/goexif/tiff"
	"fmt"
)

// MetadataInfo represents a simplified map of metadata tags and values
type MetadataInfo map[string]string

// PrivacyScore represents the calculated risk of the metadata
type PrivacyScore struct {
	Level       string // "High", "Medium", "Low"
	Score       int    // 0-100
	GPSFound    bool
	DeviceFound bool
	AuthorFound bool
	Lat         float64
	Lon         float64
}

// CalculatePrivacyScore analyzes metadata tags and returns a privacy risk assessment
func CalculatePrivacyScore(meta MetadataInfo) PrivacyScore {
	score := PrivacyScore{Level: "Low", Score: 0}

	// Check GPS (High Risk)
	gpsTags := []string{"GPSLatitude", "GPSLongitude", "GPSPosition", "GPSCoordinates"}
	for _, tag := range gpsTags {
		if _, ok := meta[tag]; ok {
			score.GPSFound = true
			score.Score += 70
			break
		}
	}

	// Check Device (Medium Risk)
	deviceTags := []string{"Model", "SerialNumber", "Software", "Make", "Encoder", "CompName", "ComputerName"}
	for _, tag := range deviceTags {
		if _, ok := meta[tag]; ok {
			score.DeviceFound = true
			score.Score += 15
			break
		}
	}

	// Check Author (Medium Risk)
	authorTags := []string{"Artist", "Copyright", "Creator", "Author", "By-line", "UserComment", "Comment", "Title", "Subject"}
	for _, tag := range authorTags {
		if _, ok := meta[tag]; ok {
			score.AuthorFound = true
			score.Score += 15
			break
		}
	}

	if score.Score >= 70 {
		score.Level = "High"
	} else if score.Score >= 15 {
		score.Level = "Medium"
	}

	return score
}

// ExtractMetadata attempts to read metadata from a file.
// It prefers ExifTool if available, falling back to the goexif library.
func ExtractMetadata(filePath string) MetadataInfo {
	if IsExifToolAvailable() {
		return ExtractMetadataWithExifTool(filePath)
	}
	return extractWithExifLib(filePath)
}

func extractWithExifLib(filePath string) MetadataInfo {
	info := make(MetadataInfo)
	
	f, err := os.Open(filePath)
	if err != nil {
		return info
	}
	defer f.Close()

	x, err := exif.Decode(f)
	if err != nil {
		return info
	}

	// Walk through all tags
	x.Walk(walker{info})

	return info
}

type walker struct {
	info MetadataInfo
}

func (w walker) Walk(name exif.FieldName, tag *tiff.Tag) error {
	w.info[string(name)] = fmt.Sprintf("%v", tag)
	return nil
}
