package cleaner

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"io"
)

// CleanJPEGStream removes EXIF from a JPEG stream by decoding and re-encoding in memory.
func CleanJPEGStream(r io.Reader, w io.Writer) error {
	img, _, err := image.Decode(r)
	if err != nil {
		return err
	}
	return jpeg.Encode(w, img, nil)
}

// CleanPNGStream removes metadata from a PNG stream by decoding and re-encoding in memory.
func CleanPNGStream(r io.Reader, w io.Writer) error {
	img, _, err := image.Decode(r)
	if err != nil {
		return err
	}
	return png.Encode(w, img)
}

// CleanImageInMemory takes a byte slice and returns a cleaned byte slice.
func CleanImageInMemory(data []byte, extension string) ([]byte, error) {
	input := bytes.NewReader(data)
	var output bytes.Buffer

	var err error
	switch extension {
	case ".jpg", ".jpeg":
		err = CleanJPEGStream(input, &output)
	case ".png":
		err = CleanPNGStream(input, &output)
	default:
		return nil, nil // Unsupported for in-memory
	}

	if err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}
