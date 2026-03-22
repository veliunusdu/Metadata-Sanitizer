package server

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"metadata-sanitizer/internal/cleaner"
	"metadata-sanitizer/internal/detector"
	"metadata-sanitizer/internal/webui"
	"html/template"
	"time"
)

const MaxUploadSize = 50 * 1024 * 1024 // 50 MB

// Directory to store processed files for display
const WorkDir = "work_files"

type Result struct {
	OriginalFile     string
	CleanedFile      string
	OriginalMetadata cleaner.MetadataInfo
	CleanedMetadata  cleaner.MetadataInfo
	FileType         string
	Privacy          cleaner.PrivacyScore
}

type Server struct{}

func NewServer() *Server {
	// Ensure work directory exists
	os.MkdirAll(WorkDir, os.ModePerm)
	
	// Start background cleanup routine (Zero-Persistence)
	go startCleanupRoutine()
	
	return &Server{}
}

func startCleanupRoutine() {
	ticker := time.NewTicker(5 * time.Minute)
	for range ticker.C {
		files, err := os.ReadDir(WorkDir)
		if err != nil {
			continue
		}
		for _, f := range files {
			info, err := f.Info()
			if err != nil {
				continue
			}
			// Delete files older than 10 minutes
			if time.Since(info.ModTime()) > 10*time.Minute {
				os.Remove(filepath.Join(WorkDir, f.Name()))
			}
		}
	}
}

func (s *Server) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.homeHandler)
	mux.HandleFunc("/upload", s.uploadHandler)
	mux.HandleFunc("/bulk-upload", s.bulkUploadHandler)
	
	staticFS := http.FS(webui.Assets)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(staticFS)))
	
	// Serve work files (originals and cleaned) for display
	mux.Handle("/files/", http.StripPrefix("/files/", http.FileServer(http.Dir(WorkDir))))
	
	return mux
}

func (s *Server) bulkUploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	// For bulk, let's use a larger parse limit if many files
	err := r.ParseMultipartForm(100 * 1024 * 1024) // 100 MB total for the request
	if err != nil {
		http.Error(w, "Multipart form parse error", http.StatusBadRequest)
		return
	}

	files := r.MultipartForm.File["file"] // Dropzone often sends them individually though, but let's handle multiple
	if len(files) == 0 {
		http.Error(w, "No files uploaded", http.StatusBadRequest)
		return
	}

	sessionID := fmt.Sprintf("session_%d", time.Now().UnixNano())
	sessionDir := filepath.Join(WorkDir, sessionID)
	os.MkdirAll(sessionDir, os.ModePerm)

	cleanedPaths := []string{}
	opts := cleaner.CleaningOptions{true, true, true, true} // Bulk defaults to full

	for _, fHeader := range files {
		f, _ := fHeader.Open()
		
		tempPath := filepath.Join(sessionDir, fHeader.Filename)
		out, _ := os.Create(tempPath)
		io.Copy(out, f)
		out.Close()
		f.Close()

		fileType := detector.DetectFileType(tempPath)
		switch fileType {
		case detector.TypeImage:
			cleaner.CleanImageMetadata(tempPath, opts)
		case detector.TypePDF:
			cleaner.CleanPDFMetadata(tempPath, opts)
		case detector.TypeVideo, detector.TypeAudio:
			cleaner.CleanMediaMetadata(tempPath, opts)
		case detector.TypeOffice:
			cleaner.CleanOfficeMetadata(tempPath, opts)
		}
		cleanedPaths = append(cleanedPaths, tempPath)
	}

	// Zip the results
	zipFileName := "clean_files_" + sessionID + ".zip"
	zipPath := filepath.Join(WorkDir, zipFileName)
	err = cleaner.ZipFiles(zipPath, cleanedPaths)
	if err != nil {
		http.Error(w, "Zipping failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Send back the ZIP file path as JSON so the frontend can download it
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"zipUrl": "/files/%s"}`, zipFileName)
}

func (s *Server) homeHandler(w http.ResponseWriter, r *http.Request) {
	data := struct {
		Result
		FFMPEGAvailable   bool
		ExifToolAvailable bool
	}{
		FFMPEGAvailable:   cleaner.IsFFMPEGAvailable(),
		ExifToolAvailable: cleaner.IsExifToolAvailable(),
	}

	tmpl, err := template.ParseFS(webui.Assets, "templates/index.html")
	if err != nil {
		http.Error(w, fmt.Sprintf("Template error: %v", err), http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, data)
}

func (s *Server) uploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, MaxUploadSize)
	if err := r.ParseMultipartForm(MaxUploadSize); err != nil {
		http.Error(w, "File too large (Max 50MB)", http.StatusRequestEntityTooLarge)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Failed to read uploaded file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// 1. Save Original
	origFileName := "orig_" + header.Filename
	origPath := filepath.Join(WorkDir, origFileName)
	outOrig, err := os.Create(origPath)
	if err != nil {
		http.Error(w, "Failed to save original file", http.StatusInternalServerError)
		return
	}
	io.Copy(outOrig, file)
	outOrig.Close()

	// 2. Extract Before Metadata
	beforeMeta := cleaner.ExtractMetadata(origPath)

	// 3. Create Clean Version
	cleanFileName := "clean_" + header.Filename
	cleanPath := filepath.Join(WorkDir, cleanFileName)
	
	// Copy original to cleanPath first as our cleaners work on existing files or specific outputs
	// For simplicity, we just copy then clean the copy
	copyOriginal(origPath, cleanPath)

	fileType := detector.DetectFileType(cleanPath)
	if fileType == detector.TypeOther {
		http.Error(w, "Unsupported file type", http.StatusBadRequest)
		return
	}

	// Parse selective options
	opts := cleaner.CleaningOptions{
		RemoveGPS:    r.FormValue("remove_gps") == "on",
		RemoveDevice: r.FormValue("remove_device") == "on",
		RemoveTime:   r.FormValue("remove_time") == "on",
		RemoveAuthor: r.FormValue("remove_author") == "on",
	}

	// If NO options were selected, assume the user wants EVERYTHING removed (default behavior)
	if !opts.RemoveGPS && !opts.RemoveDevice && !opts.RemoveTime && !opts.RemoveAuthor {
		opts = cleaner.CleaningOptions{true, true, true, true}
	}

	var cleanErr error
	switch fileType {
	case detector.TypeImage:
		cleanErr = cleaner.CleanImageMetadata(cleanPath, opts)
	case detector.TypePDF:
		cleanErr = cleaner.CleanPDFMetadata(cleanPath, opts)
	case detector.TypeVideo, detector.TypeAudio:
		cleanErr = cleaner.CleanMediaMetadata(cleanPath, opts)
	case detector.TypeOffice:
		cleanErr = cleaner.CleanOfficeMetadata(cleanPath, opts)
	}

	if cleanErr != nil {
		http.Error(w, fmt.Sprintf("Sanitization failed: %v", cleanErr), http.StatusInternalServerError)
		return
	}

	// 4. Extract After Metadata
	afterMeta := cleaner.ExtractMetadata(cleanPath)

	// 5. Calculate Privacy Risk
	privacyScore := cleaner.CalculatePrivacyScore(beforeMeta)

	// 6. Render result page
	data := struct {
		Result
		FFMPEGAvailable   bool
		ExifToolAvailable bool
	}{
		Result: Result{
			OriginalFile:     "/files/" + origFileName,
			CleanedFile:      "/files/" + cleanFileName,
			OriginalMetadata: beforeMeta,
			CleanedMetadata:  afterMeta,
			FileType:         string(fileType),
			Privacy:          privacyScore,
		},
		FFMPEGAvailable:   cleaner.IsFFMPEGAvailable(),
		ExifToolAvailable: cleaner.IsExifToolAvailable(),
	}

	tmpl, err := template.ParseFS(webui.Assets, "templates/index.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, data)
}

func copyOriginal(src, dst string) error {
	source, err := os.Open(src)
	if err != nil {
		return err
	}
	defer source.Close()

	destination, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destination.Close()

	_, err = io.Copy(destination, source)
	return err
}
