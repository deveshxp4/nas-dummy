package handlers

import (
	"database/sql"
	"familynas/middleware"
	"familynas/storage"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const MaxUploadSize = 100 * 1024 * 1024 // 100MB

type FileInfo struct {
	ID       int
	Filename string
	Size     int64
	IsShared bool
	Owner    string
	IsFolder bool
}

// Dashboard shows user's files and shared files
func Dashboard(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	username, _ := storage.GetUsername(userID)

	// Get current path from query parameter
	currentPath := r.URL.Query().Get("path")
	isShared := r.URL.Query().Get("shared") == "true"

	// Sanitize path to prevent traversal
	if currentPath != "" {
		currentPath = filepath.Clean(currentPath)
		if strings.Contains(currentPath, "..") {
			currentPath = ""
		}
	}

	// Calculate parent path for back button
	parentPath := ""
	if currentPath != "" {
		parentPath = filepath.Dir(currentPath)
		if parentPath == "." {
			parentPath = ""
		}
	}

	// Build full path for filesystem
	var basePath string
	if isShared {
		basePath = filepath.Join("uploads", "shared", currentPath)
	} else {
		basePath = filepath.Join("uploads", "private", username, currentPath)
	}

	// Get user's private files in current directory
	privateFiles := []FileInfo{}
	if !isShared {
		privateFiles = getFilesInDirectory(basePath, userID, false, currentPath)
	}

	// Get shared files in current directory
	sharedFiles := []FileInfo{}
	if isShared || currentPath == "" {
		sharedPath := filepath.Join("uploads", "shared", currentPath)
		sharedFiles = getFilesInDirectory(sharedPath, 0, true, currentPath)
	}

	// Build breadcrumbs
	breadcrumbs := buildBreadcrumbs(currentPath, isShared)

	// Get storage stats
	storageStats := storage.GetStorageStats(username)

	tmpl, _ := template.ParseFiles("templates/dashboard.html")
	tmpl.Execute(w, map[string]interface{}{
		"Username":          username,
		"PrivateFiles":      privateFiles,
		"SharedFiles":       sharedFiles,
		"CurrentPath":       currentPath,
		"ParentPath":        parentPath,
		"IsShared":          isShared,
		"Breadcrumbs":       breadcrumbs,
		"TotalStorage":      storageStats.TotalStorage,
		"TotalUsed":         storageStats.TotalUsed,
		"TotalUsagePercent": storageStats.TotalUsagePercent,
		"UserStorage":       storageStats.UserStorage,
		"UserUsed":          storageStats.UserUsed,
		"UserUsagePercent":  storageStats.UserUsagePercent,
	})
}

// getFilesInDirectory reads files from filesystem directory
func getFilesInDirectory(dirPath string, ownerID int, isShared bool, relativePath string) []FileInfo {
	files := []FileInfo{}

	// Read directory
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return files
	}

	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}

		fileInfo := FileInfo{
			Filename: entry.Name(),
			Size:     info.Size(),
			IsFolder: entry.IsDir(),
			IsShared: isShared,
		}

		// Get owner from database if available
		if isShared {
			var owner string
			storage.DB.QueryRow("SELECT u.username FROM files f JOIN users u ON f.owner_id = u.id WHERE f.path = ?",
				filepath.Join(dirPath, entry.Name())).Scan(&owner)
			fileInfo.Owner = owner
		}

		files = append(files, fileInfo)
	}

	return files
}

// buildBreadcrumbs creates navigation breadcrumbs
func buildBreadcrumbs(currentPath string, isShared bool) []map[string]string {
	breadcrumbs := []map[string]string{
		{"Name": "Home", "Path": "", "IsShared": fmt.Sprintf("%t", isShared)},
	}

	if currentPath == "" {
		return breadcrumbs
	}

	parts := strings.Split(currentPath, string(filepath.Separator))
	accumulatedPath := ""

	for _, part := range parts {
		if part == "" {
			continue
		}
		if accumulatedPath == "" {
			accumulatedPath = part
		} else {
			accumulatedPath = filepath.Join(accumulatedPath, part)
		}
		breadcrumbs = append(breadcrumbs, map[string]string{
			"Name":     part,
			"Path":     accumulatedPath,
			"IsShared": fmt.Sprintf("%t", isShared),
		})
	}

	return breadcrumbs
}

// Upload handles file uploads with sanitization
func Upload(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	username, _ := storage.GetUsername(userID)

	// Limit request body size
	r.Body = http.MaxBytesReader(w, r.Body, MaxUploadSize)

	if err := r.ParseMultipartForm(MaxUploadSize); err != nil {
		http.Error(w, "File too large (max 100MB)", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "No file uploaded", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Sanitize filename using filepath.Base to prevent path traversal
	filename := filepath.Base(header.Filename)
	if filename == "." || filename == "/" {
		http.Error(w, "Invalid filename", http.StatusBadRequest)
		return
	}

	// Check if shared upload and current path
	isShared := r.FormValue("shared") == "true"
	currentPath := r.FormValue("current_path")
	var destPath string

	if isShared {
		destPath = filepath.Join("uploads", "shared", currentPath, filename)
	} else {
		destPath = filepath.Join("uploads", "private", username, currentPath, filename)
	}

	// Ensure directory exists
	os.MkdirAll(filepath.Dir(destPath), 0755)

	// Create destination file
	dst, err := os.Create(destPath)
	if err != nil {
		http.Error(w, "Failed to save file", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	// Copy uploaded file to destination
	size, err := io.Copy(dst, file)
	if err != nil {
		http.Error(w, "Failed to save file", http.StatusInternalServerError)
		return
	}

	// Record in database
	_, err = storage.DB.Exec(
		"INSERT INTO files (filename, owner_id, is_shared, size, path) VALUES (?, ?, ?, ?, ?)",
		filename, userID, isShared, size, destPath,
	)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Redirect back to current folder
	redirectURL := "/dashboard"
	if currentPath != "" {
		redirectURL = fmt.Sprintf("/dashboard?path=%s&shared=%t", currentPath, isShared)
	}
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

// Download serves file with proper Content-Type
func Download(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	filename := strings.TrimPrefix(r.URL.Path, "/download/")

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

	// Serve file with appropriate Content-Type
	http.ServeFile(w, r, path)
}

// Delete removes file (owner only)
func Delete(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	filename := strings.TrimPrefix(r.URL.Path, "/delete/")

	// Get file info
	var fileID, ownerID int
	var path string

	err := storage.DB.QueryRow(
		"SELECT id, owner_id, path FROM files WHERE filename = ?",
		filename,
	).Scan(&fileID, &ownerID, &path)

	if err == sql.ErrNoRows {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	// Only owner can delete
	if ownerID != userID {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}

	// Delete from filesystem
	os.Remove(path)

	// Delete from database
	storage.DB.Exec("DELETE FROM files WHERE id = ?", fileID)

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "File deleted")
}

// CreateFolder creates a new folder in private or shared storage
func CreateFolder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID := middleware.GetUserID(r)
	username, _ := storage.GetUsername(userID)

	// Get folder name and location
	folderName := strings.TrimSpace(r.FormValue("foldername"))
	isShared := r.FormValue("shared") == "true"
	currentPath := r.FormValue("current_path")

	// Sanitize folder name
	folderName = filepath.Base(folderName)
	if folderName == "" || folderName == "." || folderName == "/" {
		http.Error(w, "Invalid folder name", http.StatusBadRequest)
		return
	}

	// Determine path
	var destPath string
	if isShared {
		destPath = filepath.Join("uploads", "shared", currentPath, folderName)
	} else {
		destPath = filepath.Join("uploads", "private", username, currentPath, folderName)
	}

	// Create folder on filesystem
	if err := os.MkdirAll(destPath, 0755); err != nil {
		http.Error(w, "Failed to create folder", http.StatusInternalServerError)
		return
	}

	// Record in database
	_, err := storage.DB.Exec(
		"INSERT INTO files (filename, owner_id, is_shared, size, path, is_folder) VALUES (?, ?, ?, ?, ?, ?)",
		folderName, userID, isShared, 0, destPath, 1,
	)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Redirect back to current folder
	redirectURL := "/dashboard"
	if currentPath != "" {
		redirectURL = fmt.Sprintf("/dashboard?path=%s&shared=%t", currentPath, isShared)
	}
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}
