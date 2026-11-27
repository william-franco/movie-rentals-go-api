package store

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/william-franco/movie-rentals-go-api/internal/config"
	"github.com/william-franco/movie-rentals-go-api/internal/domain"
	"golang.org/x/crypto/bcrypt"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("conflict")

// Store wraps SQLite persistence.
type Store struct {
	db *sql.DB
}

// Open opens or creates the database at path and runs migrations.
func Open(path string) (*Store, error) {
	if path != ":memory:" {
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.Migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := s.SeedAdmin(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

// Migrate applies schema.sql.
func (s *Store) Migrate() error {
	_, err := s.db.Exec(schemaSQL)
	return err
}

// SeedAdmin creates admin from env when missing.
func (s *Store) SeedAdmin(ctx context.Context) error {
	email := config.AdminEmail()
	pass := config.AdminPassword()
	if email == "" || pass == "" {
		return nil
	}
	_, err := s.AdminByEmail(ctx, email)
	if err == nil {
		return nil
	}
	if !errors.Is(err, ErrNotFound) {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	_, err = s.CreateAdmin(ctx, "Admin", email, string(hash), now)
	return err
}

func (s *Store) CreateAdmin(ctx context.Context, name, email, passwordHash string, now time.Time) (*domain.Admin, error) {
	ts := now.UTC().Format(time.RFC3339)
	email = strings.ToLower(strings.TrimSpace(email))
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO admins (name, email, password_hash, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		name, email, passwordHash, ts, ts,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, ErrConflict
		}
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &domain.Admin{ID: id, Name: name, Email: email, PasswordHash: passwordHash, CreatedAt: now, UpdatedAt: now}, nil
}

func (s *Store) AdminByEmail(ctx context.Context, email string) (*domain.Admin, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, created_at, updated_at FROM admins WHERE email = ?`,
		strings.ToLower(strings.TrimSpace(email)),
	)
	return scanAdmin(row)
}

func (s *Store) AdminByID(ctx context.Context, id int64) (*domain.Admin, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, created_at, updated_at FROM admins WHERE id = ?`, id,
	)
	return scanAdmin(row)
}

func scanAdmin(row *sql.Row) (*domain.Admin, error) {
	var a domain.Admin
	var created, updated string
	if err := row.Scan(&a.ID, &a.Name, &a.Email, &a.PasswordHash, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	var err error
	a.CreatedAt, err = time.Parse(time.RFC3339, created)
	if err != nil {
		return nil, err
	}
	a.UpdatedAt, err = time.Parse(time.RFC3339, updated)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Store) CreateClient(ctx context.Context, c *domain.Client) (*domain.Client, error) {
	ts := c.CreatedAt.UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO clients (name, email, password_hash, phone, cep, street, number, complement, neighborhood, city, state, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.Name, strings.ToLower(strings.TrimSpace(c.Email)), c.PasswordHash,
		c.Phone, c.CEP, c.Street, c.Number, nullIfEmpty(c.Complement),
		c.Neighborhood, c.City, c.State, ts, ts,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, ErrConflict
		}
		return nil, err
	}
	id, _ := res.LastInsertId()
	out := *c
	out.ID = id
	return &out, nil
}

func (s *Store) ClientByEmail(ctx context.Context, email string) (*domain.Client, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, phone, cep, street, number, complement, neighborhood, city, state, created_at, updated_at
		 FROM clients WHERE email = ?`, strings.ToLower(strings.TrimSpace(email)),
	)
	return scanClient(row)
}

func (s *Store) ClientByID(ctx context.Context, id int64) (*domain.Client, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, phone, cep, street, number, complement, neighborhood, city, state, created_at, updated_at
		 FROM clients WHERE id = ?`, id,
	)
	return scanClient(row)
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanClient(scanner rowScanner) (*domain.Client, error) {
	var c domain.Client
	var comp sql.NullString
	var created, updated string
	if err := scanner.Scan(&c.ID, &c.Name, &c.Email, &c.PasswordHash, &c.Phone, &c.CEP, &c.Street, &c.Number,
		&comp, &c.Neighborhood, &c.City, &c.State, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if comp.Valid {
		c.Complement = comp.String
	}
	var err error
	c.CreatedAt, err = time.Parse(time.RFC3339, created)
	if err != nil {
		return nil, err
	}
	c.UpdatedAt, err = time.Parse(time.RFC3339, updated)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func nullIfEmpty(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}

func (s *Store) CreateMovie(ctx context.Context, m *domain.Movie) (*domain.Movie, error) {
	ts := m.CreatedAt.UTC().Format(time.RFC3339)
	tsUp := m.UpdatedAt.UTC().Format(time.RFC3339)
	var year any
	if m.ReleaseYear != nil {
		year = *m.ReleaseYear
	}
	res, err := s.db.ExecContext(ctx,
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

func (s *Store) UpdateMovie(ctx context.Context, m *domain.Movie) (*domain.Movie, error) {
	tsUp := m.UpdatedAt.UTC().Format(time.RFC3339)
	var year any
	if m.ReleaseYear != nil {
		year = *m.ReleaseYear
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE movies SET title=?, director=?, release_year=?, updated_at=? WHERE id=?`,
		m.Title, m.Director, year, tsUp, m.ID,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	return s.MovieByID(ctx, m.ID)
}

func (s *Store) ListMovies(ctx context.Context, limit, offset int) ([]domain.Movie, error) {
	limit, offset = paginate(limit, offset)
	rows, err := s.db.QueryContext(ctx,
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

func (s *Store) MovieByID(ctx context.Context, id int64) (*domain.Movie, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, title, director, release_year, created_by_admin_id, created_at, updated_at FROM movies WHERE id = ?`, id,
	)
	return scanMovieRow(row)
}

func scanMovieRow(scanner rowScanner) (*domain.Movie, error) {
	var m domain.Movie
	var year sql.NullInt64
	var created, updated string
	if err := scanner.Scan(&m.ID, &m.Title, &m.Director, &year, &m.CreatedByAdminID, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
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

func (s *Store) CreateRental(ctx context.Context, r *domain.Rental) (*domain.Rental, error) {
	ts := r.CreatedAt.UTC().Format(time.RFC3339)
	tsUp := r.UpdatedAt.UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO rentals (movie_id, rented_by_client_id, price_cents, due_date, returned_at, fine_cents, created_at, updated_at)
		 VALUES (?, ?, ?, ?, NULL, 0, ?, ?)`,
		r.MovieID, r.RentedByClientID, r.PriceCents, r.DueDate, ts, tsUp,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	out := *r
	out.ID = id
	return &out, nil
}

func (s *Store) UpdateRentalReturn(ctx context.Context, id int64, returnedAt time.Time, fineCents int64, updatedAt time.Time) (*domain.Rental, error) {
	ts := returnedAt.UTC().Format(time.RFC3339)
	tsUp := updatedAt.UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx,
		`UPDATE rentals SET returned_at = ?, fine_cents = ?, updated_at = ?
		 WHERE id = ? AND returned_at IS NULL`,
		ts, fineCents, tsUp, id,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		existing, e := s.RentalByID(ctx, id)
		if e != nil {
			return nil, e
		}
		if existing.ReturnedAt != nil {
			return nil, ErrConflict
		}
		return nil, ErrNotFound
	}
	return s.RentalByID(ctx, id)
}

func (s *Store) ListRentals(ctx context.Context, limit, offset int) ([]domain.Rental, error) {
	limit, offset = paginate(limit, offset)
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, movie_id, rented_by_client_id, price_cents, due_date, returned_at, fine_cents, created_at, updated_at
		 FROM rentals ORDER BY created_at DESC LIMIT ? OFFSET ?`, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.Rental
	for rows.Next() {
		r, err := scanRentalRow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *r)
	}
	return list, rows.Err()
}

func (s *Store) ListRentalsByClient(ctx context.Context, clientID int64, limit, offset int) ([]domain.Rental, error) {
	limit, offset = paginate(limit, offset)
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, movie_id, rented_by_client_id, price_cents, due_date, returned_at, fine_cents, created_at, updated_at
		 FROM rentals WHERE rented_by_client_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		clientID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.Rental
	for rows.Next() {
		r, err := scanRentalRow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *r)
	}
	return list, rows.Err()
}

func (s *Store) RentalByID(ctx context.Context, id int64) (*domain.Rental, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, movie_id, rented_by_client_id, price_cents, due_date, returned_at, fine_cents, created_at, updated_at FROM rentals WHERE id = ?`, id,
	)
	return scanRentalRow(row)
}

func scanRentalRow(scanner rowScanner) (*domain.Rental, error) {
	var r domain.Rental
	var returned sql.NullString
	var created, updated string
	if err := scanner.Scan(&r.ID, &r.MovieID, &r.RentedByClientID, &r.PriceCents, &r.DueDate,
		&returned, &r.FineCents, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if returned.Valid {
		t, err := time.Parse(time.RFC3339, returned.String)
		if err != nil {
			return nil, fmt.Errorf("returned_at: %w", err)
		}
		r.ReturnedAt = &t
	}
	var err error
	r.CreatedAt, err = time.Parse(time.RFC3339, created)
	if err != nil {
		return nil, err
	}
	r.UpdatedAt, err = time.Parse(time.RFC3339, updated)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func paginate(limit, offset int) (int, int) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}
