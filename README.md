# FamilyNAS - Self-Hosted Private File Server

A lightweight, secure file server built in Go for running on Android via Termux.

## Features

- **User Authentication**: Secure login with bcrypt password hashing and session tokens
- **Private Storage**: Each user has their own private folder
- **Shared Storage**: Common folder accessible to all users
- **File Operations**: Upload (100MB limit), download, delete, preview
- **Preview Support**: Images, PDFs, videos (with streaming), documents (via unoconv)
- **Security**: HttpOnly cookies, path traversal prevention, ownership validation

## Tech Stack

- Go 1.21+
- SQLite3 (github.com/mattn/go-sqlite3)
- bcrypt (golang.org/x/crypto)
- Pure HTML/CSS/JS (no frameworks)

## Project Structure

```
/nas-server
  main.go
  go.mod
  /handlers       - HTTP request handlers
  /middleware     - Authentication middleware
  /storage        - Database and user management
  /static         - CSS and JavaScript
  /templates      - HTML templates
  /uploads        - File storage
```

## Build Instructions

### 1. Install Dependencies

```bash
go mod download
```

### 2. Build for Linux/macOS

```bash
go build -o familynas main.go
```

### 3. Build for Android ARM64 (Termux)

```bash
GOOS=linux GOARCH=arm64 go build -o familynas-arm64 main.go
```

### 4. Build with CGO for SQLite (if needed)

```bash
CGO_ENABLED=1 GOOS=linux GOARCH=arm64 CC=aarch64-linux-gnu-gcc go build -o familynas-arm64 main.go
```

## Running on Termux (Android)

### 1. Install Termux and dependencies

```bash
pkg update
pkg install golang sqlite
```

### 2. Transfer the binary or build directly in Termux

```bash
# If building in Termux:
go build -o familynas main.go
```

### 3. Create initial users (see below)

### 4. Run the server

```bash
./familynas -port 8080 -storage ./uploads -db ./familynas.db
```

### 5. Access from browser

```
http://localhost:8080
```

Or from other devices on the same network:
```
http://[phone-ip]:8080
```

## Command Line Flags

- `-port`: Server port (default: 8080)
- `-storage`: Storage directory path (default: ./uploads)
- `-db`: Database file path (default: ./familynas.db)

## Creating Users

Since there's no registration UI, create users via Go script or SQLite directly.

### Option 1: Create a setup script

Create `setup_users.go`:

```go
package main

import (
	"familynas/storage"
	"log"
)

func main() {
	storage.InitDB("./familynas.db")
	defer storage.DB.Close()

	// Create users
	storage.CreateUser("mom", "password123")
	storage.CreateUser("dad", "password456")

	log.Println("Users created successfully")
}
```

Run:
```bash
go run setup_users.go
```

### Option 2: Use SQLite directly

```bash
sqlite3 familynas.db
```

Then use bcrypt hash generator online or via Go to create password hashes.

## Security Notes

- Change default passwords immediately
- Run behind HTTPS in production (use reverse proxy like nginx)
- Restrict network access if needed
- Regular backups of database and uploads folder
- Keep Go and dependencies updated

## Document Preview Requirements

For document preview (Word, Excel, PowerPoint), install unoconv:

```bash
# Termux
pkg install libreoffice unoconv

# Ubuntu/Debian
apt install unoconv

# macOS
brew install unoconv
```

## Troubleshooting

### CGO/SQLite build errors in Termux

Install build tools:
```bash
pkg install clang
```

### Port already in use

Change port with `-port` flag or kill existing process:
```bash
pkill familynas
```

### Permission denied on uploads folder

```bash
chmod -R 755 uploads/
```

## License

MIT License - Free to use and modify
