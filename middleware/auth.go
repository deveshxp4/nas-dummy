package middleware

import (
	"context"
	"familynas/storage"
	"net/http"
)

type contextKey string

const UserIDKey contextKey = "userID"

// RequireAuth validates session token from cookie
func RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Get session token from HttpOnly cookie
		cookie, err := r.Cookie("session_token")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Validate session and get user ID
		userID, err := storage.ValidateSession(cookie.Value)
		if err != nil || userID == 0 {
			// Invalid or expired session
			http.SetCookie(w, &http.Cookie{
				Name:   "session_token",
				Value:  "",
				MaxAge: -1, // Delete cookie
				Path:   "/",
			})
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Add user ID to request context for handlers to use
		ctx := context.WithValue(r.Context(), UserIDKey, userID)
		next(w, r.WithContext(ctx))
	}
}

// GetUserID extracts user ID from request context
func GetUserID(r *http.Request) int {
	userID, ok := r.Context().Value(UserIDKey).(int)
	if !ok {
		return 0
	}
	return userID
}
