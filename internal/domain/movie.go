package domain

import (
	"strings"
	"time"
)

// Movie is a catalog entry.
type Movie struct {
	ID               int64
	Title            string
	Director         string
	ReleaseYear      *int
	CreatedByAdminID int64
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// NewMovie validates fields and returns a movie without ID or timestamps.
func NewMovie(title, director string, releaseYear *int) (*Movie, error) {
	title = strings.TrimSpace(title)
	director = strings.TrimSpace(director)
	if title == "" || director == "" {
		return nil, ErrInvalidInput
	}
	if releaseYear != nil && (*releaseYear < 1888 || *releaseYear > 3000) {
		return nil, ErrInvalidInput
	}
	return &Movie{Title: title, Director: director, ReleaseYear: releaseYear}, nil
}