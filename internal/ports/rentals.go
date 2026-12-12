package ports

import (
	"context"
	"time"

	"github.com/william-franco/movie-rentals-go-api/internal/domain"
)

// RentalRepository persists rentals.
type RentalRepository interface {
	CreateRental(ctx context.Context, r *domain.Rental) (*domain.Rental, error)
	ListRentals(ctx context.Context, limit, offset int) ([]domain.Rental, error)
	ListRentalsByClient(ctx context.Context, clientID int64, limit, offset int) ([]domain.Rental, error)
	RentalByID(ctx context.Context, id int64) (*domain.Rental, error)
	UpdateRentalReturn(ctx context.Context, id int64, returnedAt time.Time, fineCents int64, updatedAt time.Time) (*domain.Rental, error)
}