package domain

import "time"

// Rental is a movie rental record.
type Rental struct {
	ID              int64
	MovieID         int64
	RentedByClientID int64
	PriceCents      int64
	DueDate         string // YYYY-MM-DD
	ReturnedAt      *time.Time
	FineCents       int64
	CreatedAt       time.Time
	UpdatedAt       time.Time
}