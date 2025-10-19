package db

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// Package represents a Polyloft package in the registry
type Package struct {
	ID          string
	Name        string
	Author      string
	Version     string
	Description string
	License     string
	EntryPoint  string
	Data        []byte // Package archive data
	Checksum    string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// PackageMetadata contains additional package information
type PackageMetadata struct {
	PackageID    string
	Dependencies []string
	Keywords     []string
	Homepage     string
	Repository   string
}

var (
	// ErrNotFound is returned when a package is not found
	ErrNotFound = errors.New("package not found")
	
	// ErrAlreadyExists is returned when a package already exists
	ErrAlreadyExists = errors.New("package already exists")
	
	// ErrInvalidVersion is returned when a version is invalid
	ErrInvalidVersion = errors.New("invalid version format")
)

// Store handles database operations using in-memory storage
type Store struct {
	mu       sync.RWMutex
	packages map[string]*Package // Key: "name@author@version"
	metadata map[string]*PackageMetadata
}

// NewStore creates a new database store
func NewStore() *Store {
	return &Store{
		packages: make(map[string]*Package),
		metadata: make(map[string]*PackageMetadata),
	}
}

// makeKey creates a unique key for a package
func makeKey(name, author, version string) string {
	return fmt.Sprintf("%s@%s@%s", name, author, version)
}

// makePartialKey creates a partial key for package lookup
func makePartialKey(name, author string) string {
	return fmt.Sprintf("%s@%s", name, author)
}

// GetPackage retrieves the latest version of a package by name and author
func (s *Store) GetPackage(name, author string) (*Package, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	prefix := makePartialKey(name, author)
	var latestPkg *Package
	
	for key, pkg := range s.packages {
		if strings.HasPrefix(key, prefix+"@") {
			if latestPkg == nil || pkg.CreatedAt.After(latestPkg.CreatedAt) {
				latestPkg = pkg
			}
		}
	}
	
	if latestPkg == nil {
		return nil, ErrNotFound
	}
	
	return latestPkg, nil
}

// GetPackageVersion retrieves a specific version of a package
func (s *Store) GetPackageVersion(name, author, version string) (*Package, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	key := makeKey(name, author, version)
	pkg, exists := s.packages[key]
	if !exists {
		return nil, ErrNotFound
	}
	
	return pkg, nil
}

// ListPackages lists all packages with pagination
func (s *Store) ListPackages(offset, limit int) ([]*Package, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	// Get unique packages (latest version only)
	uniquePackages := make(map[string]*Package)
	
	for _, pkg := range s.packages {
		key := makePartialKey(pkg.Name, pkg.Author)
		existing, exists := uniquePackages[key]
		if !exists || pkg.CreatedAt.After(existing.CreatedAt) {
			uniquePackages[key] = pkg
		}
	}
	
	// Convert to slice
	var packages []*Package
	for _, pkg := range uniquePackages {
		packages = append(packages, pkg)
	}
	
	// Apply pagination
	if offset >= len(packages) {
		return []*Package{}, nil
	}
	
	end := offset + limit
	if end > len(packages) {
		end = len(packages)
	}
	
	return packages[offset:end], nil
}

// CreatePackage creates a new package
func (s *Store) CreatePackage(pkg *Package) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	key := makeKey(pkg.Name, pkg.Author, pkg.Version)
	
	if _, exists := s.packages[key]; exists {
		return ErrAlreadyExists
	}
	
	pkg.CreatedAt = time.Now()
	pkg.UpdatedAt = time.Now()
	s.packages[key] = pkg
	
	return nil
}

// UpdatePackage updates an existing package
func (s *Store) UpdatePackage(pkg *Package) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	key := makeKey(pkg.Name, pkg.Author, pkg.Version)
	
	if _, exists := s.packages[key]; !exists {
		return ErrNotFound
	}
	
	pkg.UpdatedAt = time.Now()
	s.packages[key] = pkg
	
	return nil
}

// DeletePackage deletes a package version
func (s *Store) DeletePackage(name, author, version string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	key := makeKey(name, author, version)
	
	if _, exists := s.packages[key]; !exists {
		return ErrNotFound
	}
	
	delete(s.packages, key)
	return nil
}

// SearchPackages searches for packages by query
func (s *Store) SearchPackages(query string, offset, limit int) ([]*Package, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	query = strings.ToLower(query)
	var results []*Package
	seen := make(map[string]bool)
	
	for _, pkg := range s.packages {
		// Only include latest version of each package
		key := makePartialKey(pkg.Name, pkg.Author)
		if seen[key] {
			continue
		}
		
		// Simple search in name, author, and description
		if strings.Contains(strings.ToLower(pkg.Name), query) ||
			strings.Contains(strings.ToLower(pkg.Author), query) ||
			strings.Contains(strings.ToLower(pkg.Description), query) {
			results = append(results, pkg)
			seen[key] = true
		}
	}
	
	// Apply pagination
	if offset >= len(results) {
		return []*Package{}, nil
	}
	
	end := offset + limit
	if end > len(results) {
		end = len(results)
	}
	
	return results[offset:end], nil
}

// GetMetadata retrieves metadata for a package
func (s *Store) GetMetadata(packageID string) (*PackageMetadata, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	meta, exists := s.metadata[packageID]
	if !exists {
		return nil, ErrNotFound
	}
	
	return meta, nil
}

// SaveMetadata saves metadata for a package
func (s *Store) SaveMetadata(meta *PackageMetadata) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.metadata[meta.PackageID] = meta
	return nil
}

// GenerateID generates a unique ID
func GenerateID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}
