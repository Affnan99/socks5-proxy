package web

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"path/filepath"

	"github.com/gorilla/mux"
	"github.com/yourusername/socks5-proxy/internal/config"
)

type Server struct {
	config *config.Config
	router *mux.Router
}

func NewServer(cfg *config.Config) *Server {
	s := &Server{
		config: cfg,
		router: mux.NewRouter(),
	}

	s.routes()
	return s
}

func (s *Server) Router() http.Handler {
	return s.router
}

func (s *Server) routes() {
	// Serve static files (CSS, JS, etc.)
	fs := http.FileServer(http.Dir("./web/ui"))
	s.router.PathPrefix("/static/").Handler(http.StripPrefix("/static/", fs))

	// API routes
	api := s.router.PathPrefix("/api").Subrouter()
	api.HandleFunc("/config", s.handleGetConfig).Methods("GET")
	api.HandleFunc("/config", s.handleUpdateConfig).Methods("POST")

	// Web UI routes
	s.router.HandleFunc("/", s.handleIndex).Methods("GET")
	s.router.HandleFunc("/login", s.handleLogin).Methods("POST")
	s.router.HandleFunc("/logout", s.handleLogout).Methods("POST")
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	// Load the HTML template
	tmpl, err := template.ParseFiles(filepath.Join("web", "ui", "index.html"))
	if err != nil {
		log.Printf("Error loading template: %v", err) // Log the error
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Prepare data to pass to the template
	data := struct {
		ProxyPort int
		WebPort   int
		Username  string
		Error     string
	}{
		ProxyPort: s.config.ProxyPort,
		WebPort:   s.config.WebPort,
		Username:  s.config.Username,
		Error:     r.URL.Query().Get("error"), // Capture error messages from the URL query string
	}

	// Execute the template
	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Error executing template: %v", err) // Log the error
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	// Retrieve form values
	username := r.FormValue("username")
	password := r.FormValue("password")

	// Validate credentials
	if s.config.ValidateCredentials(username, password) {
		// Set a session or token to maintain authentication
		http.SetCookie(w, &http.Cookie{
			Name:  "session_token",
			Value: "authenticated",
			Path:  "/",
			// Expiry time can be set for a real session
		})

		http.Redirect(w, r, "/", http.StatusSeeOther) // Redirect to home page if successful
		return
	}

	// Redirect with error if credentials are invalid
	http.Redirect(w, r, "/?error=invalid_credentials", http.StatusSeeOther)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	// Clear session or authentication token
	http.SetCookie(w, &http.Cookie{
		Name:   "session_token",
		Value:  "",
		MaxAge: -1, // Immediately expire the cookie
		Path:   "/",
	})

	// Redirect to login page after logout
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (s *Server) handleGetConfig(w http.ResponseWriter, r *http.Request) {
	// Prepare configuration data to send as JSON response
	config := struct {
		ProxyPort int    `json:"proxy_port"`
		WebPort   int    `json:"web_port"`
		Username  string `json:"username"`
	}{
		ProxyPort: s.config.ProxyPort,
		WebPort:   s.config.WebPort,
		Username:  s.config.Username,
	}

	// Set response content type and encode config as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(config)
}

func (s *Server) handleUpdateConfig(w http.ResponseWriter, r *http.Request) {
	// Parse the JSON request body
	var req struct {
		ProxyPort int    `json:"proxy_port"`
		WebPort   int    `json:"web_port"`
		Username  string `json:"username"`
		Password  string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Update configuration
	s.config.UpdateCredentials(req.Username, req.Password)

	// Save new configuration values
	if req.ProxyPort > 0 {
		s.config.ProxyPort = req.ProxyPort
	}

	if req.WebPort > 0 {
		s.config.WebPort = req.WebPort
	}

	// Save the updated config to file
	if err := s.config.Save("config/config.json"); err != nil {
		http.Error(w, "Failed to save configuration", http.StatusInternalServerError)
		return
	}

	// Respond with status OK
	w.WriteHeader(http.StatusOK)
}
