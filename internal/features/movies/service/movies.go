package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/william-franco/movie-rentals-go-api/internal/common/database"
	authservice "github.com/william-franco/movie-rentals-go-api/internal/features/auth/service"
	"github.com/william-franco/movie-rentals-go-api/internal/features/movies/dto"
	"github.com/william-franco/movie-rentals-go-api/internal/features/movies/model"
)

// MovieStore is persistence for movies.
type MovieStore interface {
	CreateMovie(ctx context.Context, m *model.Movie) (*model.Movie, error)
	UpdateMovie(ctx context.Context, m *model.Movie) (*model.Movie, error)
	ListMovies(ctx context.Context, limit, offset int) ([]model.Movie, error)
	MovieByID(ctx context.Context, id int64) (*model.Movie, error)
}

// MoviesService handles movie use cases.
type MoviesService struct {
	movies MovieStore
	now    func() time.Time
}

// NewMoviesService returns MoviesService.
func NewMoviesService(movies MovieStore) *MoviesService {
	return &MoviesService{movies: movies, now: time.Now}
}

func (s *MoviesService) Create(ctx context.Context, adminID int64, req dto.CreateMovieRequest) (*dto.MovieResponse, error) {
	title := strings.TrimSpace(req.Title)
	director := strings.TrimSpace(req.Director)
	if title == "" || director == "" {
		return nil, authservice.ErrInvalidInput
	}
	if req.ReleaseYear != nil && (*req.ReleaseYear < 1888 || *req.ReleaseYear > 3000) {
		return nil, authservice.ErrInvalidInput
	}
	now := s.now()
	m := &model.Movie{
		Title: title, Director: director, ReleaseYear: req.ReleaseYear,
		CreatedByAdminID: adminID, CreatedAt: now, UpdatedAt: now,
	}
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
	title := strings.TrimSpace(req.Title)
	director := strings.TrimSpace(req.Director)
	if title == "" || director == "" {
		return nil, authservice.ErrInvalidInput
	}
	if req.ReleaseYear != nil && (*req.ReleaseYear < 1888 || *req.ReleaseYear > 3000) {
		return nil, authservice.ErrInvalidInput
	}
	existing.Title = title
	existing.Director = director
	existing.ReleaseYear = req.ReleaseYear
	existing.UpdatedAt = s.now()
	updated, err := s.movies.UpdateMovie(ctx, existing)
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

func movieToDTO(m *model.Movie) dto.MovieResponse {
	return dto.MovieResponse{
		ID: m.ID, Title: m.Title, Director: m.Director, ReleaseYear: m.ReleaseYear,
		CreatedByAdminID: m.CreatedByAdminID,
		CreatedAt:        m.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:        m.UpdatedAt.UTC().Format(time.RFC3339),
	}
}