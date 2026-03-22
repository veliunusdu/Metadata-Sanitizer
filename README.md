# Metadata Sanitizer

A tool to clean metadata from files (Images, PDFs, Videos, Audio, Office Docs, etc.).

## Project Structure

- `cmd/sanitizer/`: CLI Application
- `cmd/web/`: Web Server
- `internal/cleaner/`: Core cleaning logic (Images, PDFs, ExifTool)
- `internal/detector/`: File type detection
- `internal/webui/`: Web user interface templates and static assets
