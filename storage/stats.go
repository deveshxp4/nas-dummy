package storage

import (
	"fmt"
	"os"
	"path/filepath"
)

// StorageStats holds storage information
type StorageStats struct {
	TotalStorage      string
	TotalUsed         string
	TotalUsagePercent int
	UserStorage       string
	UserUsed          string
	UserUsagePercent  int
}

// GetStorageStats calculates storage usage for total and specific user
func GetStorageStats(username string) StorageStats {
	stats := StorageStats{}

	// Calculate total storage (all users + shared)
	totalUsed := calculateDirSize("uploads")
	totalAvailable := int64(10 * 1024 * 1024 * 1024) // 10GB default, adjust as needed

	stats.TotalUsed = formatBytes(totalUsed)
	stats.TotalStorage = formatBytes(totalAvailable)
	stats.TotalUsagePercent = int((totalUsed * 100) / totalAvailable)

	// Calculate user's private storage
	userPath := filepath.Join("uploads", "private", username)
	userUsed := calculateDirSize(userPath)
	userAvailable := int64(2 * 1024 * 1024 * 1024) // 2GB per user default

	stats.UserUsed = formatBytes(userUsed)
	stats.UserStorage = formatBytes(userAvailable)
	if userAvailable > 0 {
		stats.UserUsagePercent = int((userUsed * 100) / userAvailable)
	}

	return stats
}

// calculateDirSize recursively calculates directory size
func calculateDirSize(path string) int64 {
	var size int64

	err := filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip errors
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})

	if err != nil {
		return 0
	}

	return size
}

// formatBytes converts bytes to human-readable format
func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
