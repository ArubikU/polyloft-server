package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"sync"
	"time"
)

// User represents a registry user
type User struct {
	ID           string
	Username     string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
}

// Token represents an API token for CLI authentication
type Token struct {
	ID        string
	UserID    string
	Token     string
	CreatedAt time.Time
	ExpiresAt *time.Time
}

var (
	// ErrInvalidCredentials is returned when authentication fails
	ErrInvalidCredentials = errors.New("invalid credentials")
	
	// ErrTokenExpired is returned when a token has expired
	ErrTokenExpired = errors.New("token has expired")
	
	// ErrUnauthorized is returned when a user lacks permission
	ErrUnauthorized = errors.New("unauthorized")
	
	// ErrUserExists is returned when a user already exists
	ErrUserExists = errors.New("user already exists")
	
	// ErrUserNotFound is returned when a user is not found
	ErrUserNotFound = errors.New("user not found")
)

// Service handles authentication operations
type Service struct {
	mu     sync.RWMutex
	users  map[string]*User  // username -> user
	tokens map[string]*Token // token -> token object
}

// NewService creates a new authentication service
func NewService() *Service {
	return &Service{
		users:  make(map[string]*User),
		tokens: make(map[string]*Token),
	}
}

// Register creates a new user account with password hashing
func (s *Service) Register(username, email, password string) (*User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	// Check if user already exists
	if _, exists := s.users[username]; exists {
		return nil, ErrUserExists
	}
	
	// Hash password
	passwordHash := hashPassword(password)
	
	user := &User{
		ID:           generateID(),
		Username:     username,
		Email:        email,
		PasswordHash: passwordHash,
		CreatedAt:    time.Now(),
	}
	
	s.users[username] = user
	return user, nil
}

// Login authenticates a user and returns a token
func (s *Service) Login(username, password string) (*Token, error) {
	s.mu.RLock()
	user, exists := s.users[username]
	s.mu.RUnlock()
	
	if !exists {
		return nil, ErrInvalidCredentials
	}
	
	// Verify password
	if user.PasswordHash != hashPassword(password) {
		return nil, ErrInvalidCredentials
	}
	
	// Generate token (expires in 30 days)
	expiresAt := time.Now().Add(30 * 24 * time.Hour)
	return s.GenerateToken(user.ID, &expiresAt)
}

// GenerateToken creates a new API token for a user
func (s *Service) GenerateToken(userID string, expiresAt *time.Time) (*Token, error) {
	// Generate random token
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	tokenString := base64.URLEncoding.EncodeToString(b)
	
	token := &Token{
		ID:        generateID(),
		UserID:    userID,
		Token:     tokenString,
		CreatedAt: time.Now(),
		ExpiresAt: expiresAt,
	}
	
	s.mu.Lock()
	s.tokens[tokenString] = token
	s.mu.Unlock()
	
	return token, nil
}

// ValidateToken checks if a token is valid and returns the associated user
func (s *Service) ValidateToken(tokenString string) (*User, error) {
	s.mu.RLock()
	token, exists := s.tokens[tokenString]
	s.mu.RUnlock()
	
	if !exists {
		return nil, ErrInvalidCredentials
	}
	
	// Check if token is expired
	if token.ExpiresAt != nil && time.Now().After(*token.ExpiresAt) {
		return nil, ErrTokenExpired
	}
	
	// Find user
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	for _, user := range s.users {
		if user.ID == token.UserID {
			return user, nil
		}
	}
	
	return nil, ErrUserNotFound
}

// RevokeToken invalidates a token
func (s *Service) RevokeToken(tokenString string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if _, exists := s.tokens[tokenString]; !exists {
		return ErrInvalidCredentials
	}
	
	delete(s.tokens, tokenString)
	return nil
}

// GetUserByUsername returns a user by username
func (s *Service) GetUserByUsername(username string) (*User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	user, exists := s.users[username]
	if !exists {
		return nil, ErrUserNotFound
	}
	
	return user, nil
}

// generateID generates a unique ID
func generateID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}

// hashPassword creates a SHA-256 hash of the password
func hashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:])
}
