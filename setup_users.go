package main

import (
	"bufio"
	"familynas/storage"
	"fmt"
	"log"
	"os"
	"strings"
	"syscall"

	"golang.org/x/crypto/ssh/terminal"
)

func main() {
	// Initialize database
	if err := storage.InitDB("./familynas.db"); err != nil {
		log.Fatal("Database initialization failed:", err)
	}
	defer storage.DB.Close()

	reader := bufio.NewReader(os.Stdin)

	fmt.Println("=== FamilyNAS User Setup ===")
	fmt.Println()

	for {
		// Get username
		fmt.Print("Enter username (or 'quit' to exit): ")
		username, _ := reader.ReadString('\n')
		username = strings.TrimSpace(username)

		if username == "quit" {
			break
		}

		if username == "" {
			fmt.Println("Username cannot be empty")
			continue
		}

		// Get password (hidden input)
		fmt.Print("Enter password: ")
		passwordBytes, err := terminal.ReadPassword(int(syscall.Stdin))
		fmt.Println()
		if err != nil {
			fmt.Println("Error reading password:", err)
			continue
		}
		password := string(passwordBytes)

		if len(password) < 6 {
			fmt.Println("Password must be at least 6 characters")
			continue
		}

		// Create user
		if err := storage.CreateUser(username, password); err != nil {
			fmt.Println("Error creating user:", err)
			continue
		}

		fmt.Printf("✓ User '%s' created successfully\n\n", username)

		// Create private folder
		os.MkdirAll("./uploads/private/"+username, 0755)
	}

	fmt.Println("Setup complete!")
}
