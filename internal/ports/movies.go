package ports

import (
	"context"

	"github.com/william-franco/movie-rentals-go-api/internal/domain"
)

// MovieRepository persists movies.
type MovieRepository interface {
	CreateMovie(ctx context.Context, m *domain.Movie) (*domain.Movie, error)
	UpdateMovie(ctx context.Context, m *domain.Movie) (*domain.Movie, error)
	ListMovies(ctx context.Context, limit, offset int) ([]domain.Movie, error)
	MovieByID(ctx context.Context, id int64) (*domain.Movie, error)
}