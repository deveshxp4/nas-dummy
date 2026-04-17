package main

import (
	"familynas/handlers"
	"familynas/middleware"
	"familynas/storage"
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	// Command line flags
	port := flag.String("port", "8080", "Server port")
	storagePath := flag.String("storage", "./uploads", "Storage directory path")
	dbPath := flag.String("db", "./familynas.db", "Database file path")
	flag.Parse()

	// Initialize database
	if err := storage.InitDB(*dbPath); err != nil {
		log.Fatal("Database initialization failed:", err)
	}
	defer storage.DB.Close()

	// Ensure storage directories exist
	dirs := []string{
		filepath.Join(*storagePath, "shared"),
		filepath.Join(*storagePath, "private", "mom"),
		filepath.Join(*storagePath, "private", "dad"),
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Fatal("Failed to create directory:", dir, err)
		}
	}

	// Setup routes
	http.HandleFunc("/login", handlers.LoginPage)
	http.HandleFunc("/logout", middleware.RequireAuth(handlers.Logout))
	http.HandleFunc("/dashboard", middleware.RequireAuth(handlers.Dashboard))
	http.HandleFunc("/upload", middleware.RequireAuth(handlers.Upload))
	http.HandleFunc("/create-folder", middleware.RequireAuth(handlers.CreateFolder))
	http.HandleFunc("/download/", middleware.RequireAuth(handlers.Download))
	http.HandleFunc("/preview/", middleware.RequireAuth(handlers.Preview))
	http.HandleFunc("/delete/", middleware.RequireAuth(handlers.Delete))

	// Serve static files (CSS/JS)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Redirect root to dashboard
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		} else {
			http.NotFound(w, r)
		}
	})

	log.Printf("FamilyNAS server starting on port %s", *port)
	log.Printf("Storage path: %s", *storagePath)
	log.Fatal(http.ListenAndServe(":"+*port, nil))
}
