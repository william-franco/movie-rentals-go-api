package model

import "time"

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
