package handlers

import (
	"database/sql"
	"familynas/middleware"
	"familynas/storage"
	"html/template"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Preview serves preview page and handles different file types
func Preview(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	filename := strings.TrimPrefix(r.URL.Path, "/preview/")

	// Get file info from database
	var fileID, ownerID int
	var isShared bool
	var path string

	err := storage.DB.QueryRow(
		"SELECT id, owner_id, is_shared, path FROM files WHERE filename = ?",
		filename,
	).Scan(&fileID, &ownerID, &isShared, &path)

	if err == sql.ErrNoRows {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	// Check access: owner or shared file
	if ownerID != userID && !isShared {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}

	ext := strings.ToLower(filepath.Ext(filename))

	// Handle different file types
	switch {
	case isImage(ext):
		serveImage(w, r, path)
	case ext == ".pdf":
		servePDF(w, r, path)
	case isVideo(ext):
		serveVideo(w, r, path)
	case isDocument(ext):
		serveDocument(w, r, path, filename)
	default:
		// Show preview page with download link
		tmpl, _ := template.ParseFiles("templates/preview.html")
		tmpl.Execute(w, map[string]string{
			"Filename": filename,
			"Type":     "unknown",
		})
	}
}

func isImage(ext string) bool {
	return ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".gif" || ext == ".webp"
}

func isVideo(ext string) bool {
	return ext == ".mp4" || ext == ".webm" || ext == ".ogg" || ext == ".mkv" || ext == ".avi"
}

func isDocument(ext string) bool {
	return ext == ".doc" || ext == ".docx" || ext == ".odt" || ext == ".xls" || ext == ".xlsx" || ext == ".ppt" || ext == ".pptx"
}

// serveImage serves image directly for browser rendering
func serveImage(w http.ResponseWriter, r *http.Request, path string) {
	http.ServeFile(w, r, path)
}

// servePDF serves PDF with inline rendering
func servePDF(w http.ResponseWriter, r *http.Request, path string) {
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "inline")
	http.ServeFile(w, r, path)
}

// serveVideo handles HTTP range requests for streaming
func serveVideo(w http.ResponseWriter, r *http.Request, path string) {
	file, err := os.Open(path)
	if err != nil {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		http.Error(w, "File error", http.StatusInternalServerError)
		return
	}

	// ServeContent handles range requests automatically
	http.ServeContent(w, r, filepath.Base(path), stat.ModTime(), file)
}

// serveDocument converts doc to PDF via unoconv then serves
func serveDocument(w http.ResponseWriter, r *http.Request, path string, filename string) {
	// Generate PDF path in temp directory
	pdfPath := filepath.Join(os.TempDir(), strings.TrimSuffix(filename, filepath.Ext(filename))+".pdf")

	// Check if PDF already exists
	if _, err := os.Stat(pdfPath); os.IsNotExist(err) {
		// Convert using unoconv
		cmd := exec.Command("unoconv", "-f", "pdf", "-o", pdfPath, path)
		if err := cmd.Run(); err != nil {
			// If unoconv fails, offer download instead
			http.Error(w, "Preview not available. Download to view.", http.StatusInternalServerError)
			return
		}
	}

	// Serve converted PDF
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "inline")
	http.ServeFile(w, r, pdfPath)
}
