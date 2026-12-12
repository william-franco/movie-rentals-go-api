package persistence

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/william-franco/movie-rentals-go-api/internal/infrastructure/database"
	"github.com/william-franco/movie-rentals-go-api/internal/ports"
	"github.com/william-franco/movie-rentals-go-api/internal/domain"
)

// MovieRepository persists movies.
type MovieRepository struct {
	db *database.DB
}

var _ ports.MovieRepository = (*MovieRepository)(nil)

// NewMovieRepository returns MovieRepository.
func NewMovieRepository(db *database.DB) *MovieRepository {
	return &MovieRepository{db: db}
}

func (r *MovieRepository) CreateMovie(ctx context.Context, m *domain.Movie) (*domain.Movie, error) {
	ts := m.CreatedAt.UTC().Format(time.RFC3339)
	tsUp := m.UpdatedAt.UTC().Format(time.RFC3339)
	var year any
	if m.ReleaseYear != nil {
		year = *m.ReleaseYear
	}
	res, err := r.db.SQL.ExecContext(ctx,
		`INSERT INTO movies (title, director, release_year, created_by_admin_id, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		m.Title, m.Director, year, m.CreatedByAdminID, ts, tsUp,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	out := *m
	out.ID = id
	return &out, nil
}

func (r *MovieRepository) UpdateMovie(ctx context.Context, m *domain.Movie) (*domain.Movie, error) {
	tsUp := m.UpdatedAt.UTC().Format(time.RFC3339)
	var year any
	if m.ReleaseYear != nil {
		year = *m.ReleaseYear
	}
	res, err := r.db.SQL.ExecContext(ctx,
		`UPDATE movies SET title=?, director=?, release_year=?, updated_at=? WHERE id=?`,
		m.Title, m.Director, year, tsUp, m.ID,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, database.ErrNotFound
	}
	return r.MovieByID(ctx, m.ID)
}

func (r *MovieRepository) ListMovies(ctx context.Context, limit, offset int) ([]domain.Movie, error) {
	limit, offset = database.Paginate(limit, offset)
	rows, err := r.db.SQL.QueryContext(ctx,
		`SELECT id, title, director, release_year, created_by_admin_id, created_at, updated_at
		 FROM movies ORDER BY created_at DESC LIMIT ? OFFSET ?`, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.Movie
	for rows.Next() {
		m, err := scanMovieRow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *m)
	}
	return list, rows.Err()
}

func (r *MovieRepository) MovieByID(ctx context.Context, id int64) (*domain.Movie, error) {
	row := r.db.SQL.QueryRowContext(ctx,
		`SELECT id, title, director, release_year, created_by_admin_id, created_at, updated_at FROM movies WHERE id = ?`, id,
	)
	return scanMovieRow(row)
}

func scanMovieRow(scanner database.RowScanner) (*domain.Movie, error) {
	var m domain.Movie
	var year sql.NullInt64
	var created, updated string
	if err := scanner.Scan(&m.ID, &m.Title, &m.Director, &year, &m.CreatedByAdminID, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, database.ErrNotFound
		}
		return nil, err
	}
	if year.Valid {
		y := int(year.Int64)
		m.ReleaseYear = &y
	}
	var err error
	m.CreatedAt, err = time.Parse(time.RFC3339, created)
	if err != nil {
		return nil, err
	}
	m.UpdatedAt, err = time.Parse(time.RFC3339, updated)
	if err != nil {
		return nil, err
	}
	return &m, nil
}