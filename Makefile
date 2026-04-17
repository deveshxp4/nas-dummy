.PHONY: build run setup clean android

# Build for current platform
build:
	go build -o familynas main.go

# Build for Android ARM64
android:
	CGO_ENABLED=1 GOOS=linux GOARCH=arm64 go build -o familynas-arm64 main.go

# Run server locally
run: build
	./familynas -port 8080

# Setup users
setup:
	go run setup_users.go

# Clean build artifacts
clean:
	rm -f familynas familynas-arm64 familynas.db
	rm -rf uploads/*

# Install dependencies
deps:
	go mod download

# Run with custom port
run-custom:
	./familynas -port $(PORT) -storage $(STORAGE) -db $(DB)
