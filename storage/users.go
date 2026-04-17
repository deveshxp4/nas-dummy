package storage

import (
	"crypto/rand"
	"encoding/hex"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// CreateUser hashes password and inserts user
func CreateUser(username, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = DB.Exec("INSERT INTO users (username, password_hash) VALUES (?, ?)", username, string(hash))
	return err
}

// ValidateUser checks username/password and returns user ID
func ValidateUser(username, password string) (int, error) {
	var id int
	var hash string

	err := DB.QueryRow("SELECT id, password_hash FROM users WHERE username = ?", username).Scan(&id, &hash)
	if err != nil {
		return 0, err
	}

	// Compare bcrypt hash
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return 0, err
	}

	return id, nil
}

// CreateSession generates 32-byte secure token, stores with 7 day expiry
func CreateSession(userID int) (string, error) {
	// Generate cryptographically secure 32-byte token
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	token := hex.EncodeToString(bytes)

	expires := time.Now().Add(7 * 24 * time.Hour)

	_, err := DB.Exec("INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)", token, userID, expires)
	if err != nil {
		return "", err
	}

	return token, nil
}

// ValidateSession checks token and returns user ID if valid
func ValidateSession(token string) (int, error) {
	var userID int
	var expires time.Time

	err := DB.QueryRow("SELECT user_id, expires_at FROM sessions WHERE token = ?", token).Scan(&userID, &expires)
	if err != nil {
		return 0, err
	}

	// Check expiry
	if time.Now().After(expires) {
		DB.Exec("DELETE FROM sessions WHERE token = ?", token)
		return 0, nil
	}

	return userID, nil
}

// DeleteSession removes session token
func DeleteSession(token string) error {
	_, err := DB.Exec("DELETE FROM sessions WHERE token = ?", token)
	return err
}

// GetUsername retrieves username by user ID
func GetUsername(userID int) (string, error) {
	var username string
	err := DB.QueryRow("SELECT username FROM users WHERE id = ?", userID).Scan(&username)
	return username, err
}
