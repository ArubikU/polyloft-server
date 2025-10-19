package api

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ArubikU/polyloft/server/auth"
	"github.com/ArubikU/polyloft/server/db"
)

// Server represents the API server
type Server struct {
	addr        string
	authService *auth.Service
	store       *db.Store
}

// NewServer creates a new API server
func NewServer(addr string) *Server {
	return &Server{
		addr:        addr,
		authService: auth.NewService(),
		store:       db.NewStore(),
	}
}

// Start starts the API server
func (s *Server) Start() error {
	mux := http.NewServeMux()
	
	// Health check endpoint
	mux.HandleFunc("/health", s.handleHealth)
	
	// Package endpoints
	mux.HandleFunc("/api/packages", s.handlePackages)
	mux.HandleFunc("/api/packages/", s.handlePackageDetails)
	mux.HandleFunc("/api/download/", s.handlePackageDownload)
	mux.HandleFunc("/api/search", s.handleSearch)
	
	// Auth endpoints
	mux.HandleFunc("/api/auth/register", s.handleRegister)
	mux.HandleFunc("/api/auth/login", s.handleLogin)
	mux.HandleFunc("/api/auth/token", s.handleToken)
	
	fmt.Printf("🚀 Polyloft Registry Server starting on %s\n", s.addr)
	return http.ListenAndServe(s.addr, s.corsMiddleware(mux))
}

// corsMiddleware adds CORS headers
func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		next.ServeHTTP(w, r)
	})
}

// handleHealth returns server health status
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "ok",
		"version": "0.2.0",
	})
}

// handlePackages handles package listing and publishing
func (s *Server) handlePackages(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	switch r.Method {
	case http.MethodGet:
		s.listPackages(w, r)
	case http.MethodPost:
		s.publishPackage(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "Method not allowed"})
	}
}

// listPackages lists all packages with pagination
func (s *Server) listPackages(w http.ResponseWriter, r *http.Request) {
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	
	if limit == 0 {
		limit = 20
	}
	
	packages, err := s.store.ListPackages(offset, limit)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	
	// Convert to response format
	var response []map[string]interface{}
	for _, pkg := range packages {
		response = append(response, map[string]interface{}{
			"name":        pkg.Name,
			"author":      pkg.Author,
			"version":     pkg.Version,
			"description": pkg.Description,
			"created_at":  pkg.CreatedAt,
		})
	}
	
	json.NewEncoder(w).Encode(map[string]interface{}{
		"packages": response,
		"offset":   offset,
		"limit":    limit,
	})
}

// publishPackage handles package publishing
func (s *Server) publishPackage(w http.ResponseWriter, r *http.Request) {
	// Authenticate user
	user, err := s.authenticateRequest(r)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}
	
	// Parse request body
	var req struct {
		Name        string `json:"name"`
		Version     string `json:"version"`
		Description string `json:"description"`
		License     string `json:"license"`
		EntryPoint  string `json:"entry_point"`
		Checksum    string `json:"checksum"`
		Data        string `json:"data"` // Base64 encoded package data
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
		return
	}
	
	// Decode package data
	var packageData []byte
	if req.Data != "" {
		packageData, err = base64.StdEncoding.DecodeString(req.Data)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Invalid package data encoding"})
			return
		}
	}
	
	// Create package
	pkg := &db.Package{
		ID:          db.GenerateID(),
		Name:        req.Name,
		Author:      user.Username,
		Version:     req.Version,
		Description: req.Description,
		License:     req.License,
		EntryPoint:  req.EntryPoint,
		Checksum:    req.Checksum,
		Data:        packageData,
	}
	
	if err := s.store.CreatePackage(pkg); err != nil {
		if err == db.ErrAlreadyExists {
			w.WriteHeader(http.StatusConflict)
			json.NewEncoder(w).Encode(map[string]string{"error": "Package version already exists"})
		} else {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		}
		return
	}
	
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Package published successfully",
		"package": map[string]interface{}{
			"name":    pkg.Name,
			"author":  pkg.Author,
			"version": pkg.Version,
			"id":      pkg.ID,
		},
	})
}

// handlePackageDetails handles package details by name@author
func (s *Server) handlePackageDetails(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// Parse path: /api/packages/{author}/{name} or /api/packages/{author}/{name}/{version}
	path := strings.TrimPrefix(r.URL.Path, "/api/packages/")
	parts := strings.Split(path, "/")
	
	if len(parts) < 2 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid package path"})
		return
	}
	
	author := parts[0]
	name := parts[1]
	
	var pkg *db.Package
	var err error
	
	if len(parts) >= 3 {
		// Specific version requested
		version := parts[2]
		pkg, err = s.store.GetPackageVersion(name, author, version)
	} else {
		// Latest version
		pkg, err = s.store.GetPackage(name, author)
	}
	
	if err == db.ErrNotFound {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Package not found"})
		return
	} else if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	
	json.NewEncoder(w).Encode(map[string]interface{}{
		"name":        pkg.Name,
		"author":      pkg.Author,
		"version":     pkg.Version,
		"description": pkg.Description,
		"license":     pkg.License,
		"entry_point": pkg.EntryPoint,
		"checksum":    pkg.Checksum,
		"size":        len(pkg.Data),
		"created_at":  pkg.CreatedAt,
		"updated_at":  pkg.UpdatedAt,
	})
}

// handlePackageDownload handles downloading package binaries
func (s *Server) handlePackageDownload(w http.ResponseWriter, r *http.Request) {
	// Parse path: /api/download/{author}/{name} or /api/download/{author}/{name}/{version}
	path := strings.TrimPrefix(r.URL.Path, "/api/download/")
	parts := strings.Split(path, "/")
	
	if len(parts) < 2 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid download path"))
		return
	}
	
	author := parts[0]
	name := parts[1]
	
	var pkg *db.Package
	var err error
	
	if len(parts) >= 3 {
		// Specific version requested
		version := parts[2]
		pkg, err = s.store.GetPackageVersion(name, author, version)
	} else {
		// Latest version
		pkg, err = s.store.GetPackage(name, author)
	}
	
	if err == db.ErrNotFound {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("Package not found"))
		return
	} else if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Internal server error"))
		return
	}
	
	if len(pkg.Data) == 0 {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("Package data not available"))
		return
	}
	
	// Set headers for file download
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s-%s-%s.tar.gz", pkg.Name, pkg.Author, pkg.Version))
	w.Header().Set("Content-Length", strconv.Itoa(len(pkg.Data)))
	w.Header().Set("X-Checksum-SHA256", pkg.Checksum)
	
	// Write package data
	w.Write(pkg.Data)
}

// handleSearch handles package search
func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	query := r.URL.Query().Get("q")
	if query == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Query parameter 'q' is required"})
		return
	}
	
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	
	if limit == 0 {
		limit = 20
	}
	
	packages, err := s.store.SearchPackages(query, offset, limit)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	
	// Convert to response format
	var results []map[string]interface{}
	for _, pkg := range packages {
		results = append(results, map[string]interface{}{
			"name":        pkg.Name,
			"author":      pkg.Author,
			"version":     pkg.Version,
			"description": pkg.Description,
		})
	}
	
	json.NewEncoder(w).Encode(map[string]interface{}{
		"query":   query,
		"results": results,
		"count":   len(results),
	})
}

// handleRegister handles user registration
func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	
	var req struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
		return
	}
	
	user, err := s.authService.Register(req.Username, req.Email, req.Password)
	if err == auth.ErrUserExists {
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]string{"error": "User already exists"})
		return
	} else if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "User registered successfully",
		"user": map[string]interface{}{
			"id":       user.ID,
			"username": user.Username,
			"email":    user.Email,
		},
	})
}

// handleLogin handles user login
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	
	body, _ := io.ReadAll(r.Body)
	if err := json.Unmarshal(body, &req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
		return
	}
	
	token, err := s.authService.Login(req.Username, req.Password)
	if err == auth.ErrInvalidCredentials {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid credentials"})
		return
	} else if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	
	json.NewEncoder(w).Encode(map[string]interface{}{
		"token":      token.Token,
		"expires_at": token.ExpiresAt,
	})
}

// handleToken handles API token generation
func (s *Server) handleToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	
	user, err := s.authenticateRequest(r)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}
	
	// Generate new token
	expiresAt := r.URL.Query().Get("expires")
	var expiresAtTime *time.Time
	if expiresAt != "" {
		// Parse expiration time if provided
		// For now, default to 30 days
	}
	
	token, err := s.authService.GenerateToken(user.ID, expiresAtTime)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	
	json.NewEncoder(w).Encode(map[string]interface{}{
		"token":      token.Token,
		"expires_at": token.ExpiresAt,
	})
}

// authenticateRequest extracts and validates the Bearer token from the request
func (s *Server) authenticateRequest(r *http.Request) (*auth.User, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return nil, auth.ErrUnauthorized
	}
	
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		return nil, auth.ErrUnauthorized
	}
	
	return s.authService.ValidateToken(parts[1])
}
