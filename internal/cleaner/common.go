package cleaner

// Sanitizer interface can be used for different file types
type Sanitizer interface {
	Sanitize(inputPath, outputPath string) error
}
