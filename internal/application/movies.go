package application

import (
	"context"
	"errors"
	"time"

	"github.com/william-franco/movie-rentals-go-api/internal/application/dto"
	"github.com/william-franco/movie-rentals-go-api/internal/domain"
	"github.com/william-franco/movie-rentals-go-api/internal/infrastructure/database"
	"github.com/william-franco/movie-rentals-go-api/internal/ports"
)

// MoviesService handles movie use cases.
type MoviesService struct {
	movies ports.MovieRepository
	now    func() time.Time
}

// NewMoviesService returns MoviesService.
func NewMoviesService(movies ports.MovieRepository) *MoviesService {
	return &MoviesService{movies: movies, now: time.Now}
}

func (s *MoviesService) Create(ctx context.Context, adminID int64, req dto.CreateMovieRequest) (*dto.MovieResponse, error) {
	m, err := domain.NewMovie(req.Title, req.Director, req.ReleaseYear)
	if err != nil {
		return nil, err
	}
	now := s.now()
	m.CreatedByAdminID = adminID
	m.CreatedAt = now
	m.UpdatedAt = now
	created, err := s.movies.CreateMovie(ctx, m)
	if err != nil {
		return nil, err
	}
	resp := movieToDTO(created)
	return &resp, nil
}

func (s *MoviesService) List(ctx context.Context, limit, offset int) (*dto.MovieListResponse, error) {
	items, err := s.movies.ListMovies(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 20
	}
	out := make([]dto.MovieResponse, 0, len(items))
	for i := range items {
		out = append(out, movieToDTO(&items[i]))
	}
	return &dto.MovieListResponse{Items: out, Limit: limit, Offset: offset}, nil
}

func (s *MoviesService) Update(ctx context.Context, id int64, req dto.UpdateMovieRequest) (*dto.MovieResponse, error) {
	existing, err := s.movies.MovieByID(ctx, id)
	if err != nil {
		return nil, err
	}
	m, err := domain.NewMovie(req.Title, req.Director, req.ReleaseYear)
	if err != nil {
		return nil, err
	}
	m.ID = id
	m.CreatedByAdminID = existing.CreatedByAdminID
	m.CreatedAt = existing.CreatedAt
	m.UpdatedAt = s.now()
	updated, err := s.movies.UpdateMovie(ctx, m)
	if err != nil {
		return nil, err
	}
	resp := movieToDTO(updated)
	return &resp, nil
}

func (s *MoviesService) GetByID(ctx context.Context, id int64) (*dto.MovieResponse, error) {
	m, err := s.movies.MovieByID(ctx, id)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return nil, database.ErrNotFound
		}
		return nil, err
	}
	resp := movieToDTO(m)
	return &resp, nil
}

func movieToDTO(m *domain.Movie) dto.MovieResponse {
	return dto.MovieResponse{
		ID: m.ID, Title: m.Title, Director: m.Director, ReleaseYear: m.ReleaseYear,
		CreatedByAdminID: m.CreatedByAdminID,
		CreatedAt:        m.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:        m.UpdatedAt.UTC().Format(time.RFC3339),
	}
}