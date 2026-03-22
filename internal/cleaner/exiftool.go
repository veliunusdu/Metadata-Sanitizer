package cleaner

import (
	"os/exec"
	"fmt"
	"encoding/json"
)

// ExtractMetadataWithExifTool uses exiftool to extract all metadata tags as a map
func ExtractMetadataWithExifTool(filePath string) MetadataInfo {
	info := make(MetadataInfo)

	// -j for JSON output, -s for short tag names
	cmd := exec.Command("exiftool", "-j", "-s", filePath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return info
	}

	var results []map[string]interface{}
	if err := json.Unmarshal(output, &results); err != nil || len(results) == 0 {
		return info
	}

	// ExifTool returns an array with one object per file
	for k, v := range results[0] {
		// Ignore common metadata-sanitizer specific tags if any, or internal exiftool tags
		if k == "SourceFile" || k == "ExifToolVersion" || k == "Directory" || k == "FilePermissions" {
			continue
		}
		
		// Convert value to string for MetadataInfo map
		info[k] = fmt.Sprintf("%v", v)
	}

	return info
}

// CleaningOptions defines which metadata categories to remove
type CleaningOptions struct {
	RemoveGPS    bool
	RemoveDevice bool
	RemoveTime   bool
	RemoveAuthor bool
}

// CleanMetadataWithExifTool uses the exiftool command line utility to remove all metadata from a file.
func CleanMetadataWithExifTool(filePath string) error {
	cmd := exec.Command("exiftool", "-all=", "-overwrite_original", filePath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("exiftool failed: %v, output: %s", err, string(output))
	}
	return nil
}

// CleanMetadataSelective removes only specific categories of metadata using ExifTool
func CleanMetadataSelective(filePath string, opts CleaningOptions) error {
	args := []string{"-overwrite_original"}

	if opts.RemoveGPS {
		args = append(args, "-gps:all=", "-QuickTime:GPSCoordinates=")
	}
	if opts.RemoveDevice {
		args = append(args, "-make=", "-model=", "-serialnumber=", "-software=", "-encoder=", "-compname=", "-computername=")
	}
	if opts.RemoveTime {
		args = append(args, "-alldates=", "-filemodifydate=", "-filecreatedate=", "-creationdate=", "-createdate=", "-modifydate=")
	}
	if opts.RemoveAuthor {
		args = append(args, "-author=", "-creator=", "-by-line=", "-copyright=", "-artist=", "-title=", "-subject=", "-comment=", "-usercomment=", "-album=", "-composer=", "-genre=", "-track=")
	}

	args = append(args, filePath)

	cmd := exec.Command("exiftool", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("exiftool selective failed: %v, output: %s", err, string(output))
	}
	return nil
}

// IsExifToolAvailable checks if the exiftool command is available in the system.
func IsExifToolAvailable() bool {
	_, err := exec.LookPath("exiftool")
	return err == nil
}
