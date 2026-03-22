package cleaner

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// CleanMediaMetadata removes metadata from Video/Audio files using ffmpeg.
func CleanMediaMetadata(filePath string, opts CleaningOptions) error {
	// ffmpeg needs a recognized extension to determine the muxer
	ext := filepath.Ext(filePath)
	if ext == "" {
		// Fallback for files without extension, though unlikely in our server
		ext = ".media"
	}
	tempPath := filePath + ".tmp" + ext

	isFull := opts.RemoveGPS && opts.RemoveDevice && opts.RemoveTime && opts.RemoveAuthor

	// If selective is requested, prefer ExifTool as it's more granular
	if !isFull && IsExifToolAvailable() {
		return CleanMetadataSelective(filePath, opts)
	}

	if !IsFFMPEGAvailable() {
		return fmt.Errorf("ffmpeg is not installed, cannot clean media metadata")
	}

	// ffmpeg command: -hide_banner -i input -map_metadata -1 -map_chapters -1 -c copy output
	// -hide_banner suppresses the copyright/version info in output
	// -map_metadata -1 strips all global metadata
	// -map_chapters -1 strips chapter metadata
	// -c copy ensures we don't re-encode the streams, just the container
	cmd := exec.Command("ffmpeg", "-hide_banner", "-i", filePath, "-map_metadata", "-1", "-map_chapters", "-1", "-c", "copy", "-y", tempPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Cleanup temp file on failure
		os.Remove(tempPath)
		return fmt.Errorf("ffmpeg failed: %v, output: %s", err, string(output))
	}

	// Replace original
	err = os.Remove(filePath)
	if err != nil {
		os.Remove(tempPath)
		return err
	}
	return os.Rename(tempPath, filePath)
}


// IsFFMPEGAvailable checks if ffmpeg is in the PATH
func IsFFMPEGAvailable() bool {
	_, err := exec.LookPath("ffmpeg")
	return err == nil
}
