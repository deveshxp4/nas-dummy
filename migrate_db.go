package main

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	db, err := sql.Open("sqlite3", "./familynas.db")
	if err != nil {
		log.Fatal("Failed to open database:", err)
	}
	defer db.Close()

	// Add is_folder column if it doesn't exist
	_, err = db.Exec("ALTER TABLE files ADD COLUMN is_folder INTEGER DEFAULT 0")
	if err != nil {
		// Column might already exist, check error
		log.Println("Note:", err)
	} else {
		log.Println("✓ Added is_folder column to files table")
	}

	log.Println("Migration complete!")
}
