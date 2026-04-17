package handlers

import (
	"familynas/storage"
	"html/template"
	"net/http"
)

// LoginPage serves the login form
func LoginPage(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		tmpl, err := template.ParseFiles("templates/login.html")
		if err != nil {
			http.Error(w, "Template error", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
		return
	}

	// POST: handle login
	if r.Method == http.MethodPost {
		username := r.FormValue("username")
		password := r.FormValue("password")

		// Validate credentials
		userID, err := storage.ValidateUser(username, password)
		if err != nil {
			tmpl, _ := template.ParseFiles("templates/login.html")
			tmpl.Execute(w, map[string]string{"Error": "Invalid username or password"})
			return
		}

		// Create session
		token, err := storage.CreateSession(userID)
		if err != nil {
			http.Error(w, "Session creation failed", http.StatusInternalServerError)
			return
		}

		// Set HttpOnly cookie with 7 day expiry
		http.SetCookie(w, &http.Cookie{
			Name:     "session_token",
			Value:    token,
			Path:     "/",
			MaxAge:   7 * 24 * 60 * 60, // 7 days in seconds
			HttpOnly: true,              // Prevent JavaScript access
			SameSite: http.SameSiteStrictMode,
		})

		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
	}
}

// Logout deletes session and cookie
func Logout(w http.ResponseWriter, r *http.Request) {
	// Get token from cookie
	cookie, err := r.Cookie("session_token")
	if err == nil {
		// Delete session from database
		storage.DeleteSession(cookie.Value)
	}

	// Delete cookie
	http.SetCookie(w, &http.Cookie{
		Name:   "session_token",
		Value:  "",
		Path:   "/",
		MaxAge: -1, // Delete immediately
	})

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
