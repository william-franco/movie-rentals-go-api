package persistence

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/william-franco/movie-rentals-go-api/internal/domain"
	"github.com/william-franco/movie-rentals-go-api/internal/infrastructure/database"
	"github.com/william-franco/movie-rentals-go-api/internal/ports"
)

// AuthRepository persists admins and clients.
type AuthRepository struct {
	db *database.DB
}

// NewAuthRepository returns AuthRepository.
func NewAuthRepository(db *database.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

var (
	_ ports.AdminReader  = (*AuthRepository)(nil)
	_ ports.ClientWriter = (*AuthRepository)(nil)
	_ ports.ClientReader = (*AuthRepository)(nil)
)

func (r *AuthRepository) CreateAdmin(ctx context.Context, name, email, passwordHash string, now time.Time) (*domain.Admin, error) {
	ts := now.UTC().Format(time.RFC3339)
	email = strings.ToLower(strings.TrimSpace(email))
	res, err := r.db.SQL.ExecContext(ctx,
		`INSERT INTO admins (name, email, password_hash, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		name, email, passwordHash, ts, ts,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, database.ErrConflict
		}
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &domain.Admin{ID: id, Name: name, Email: email, PasswordHash: passwordHash, CreatedAt: now, UpdatedAt: now}, nil
}

func (r *AuthRepository) AdminByEmail(ctx context.Context, email string) (*domain.Admin, error) {
	row := r.db.SQL.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, created_at, updated_at FROM admins WHERE email = ?`,
		strings.ToLower(strings.TrimSpace(email)),
	)
	return scanAdmin(row)
}

func (r *AuthRepository) AdminByID(ctx context.Context, id int64) (*domain.Admin, error) {
	row := r.db.SQL.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, created_at, updated_at FROM admins WHERE id = ?`, id,
	)
	return scanAdmin(row)
}

func scanAdmin(row *sql.Row) (*domain.Admin, error) {
	var a domain.Admin
	var created, updated string
	if err := row.Scan(&a.ID, &a.Name, &a.Email, &a.PasswordHash, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, database.ErrNotFound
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

func (r *AuthRepository) CreateClient(ctx context.Context, c *domain.Client) (*domain.Client, error) {
	ts := c.CreatedAt.UTC().Format(time.RFC3339)
	res, err := r.db.SQL.ExecContext(ctx,
		`INSERT INTO clients (name, email, password_hash, phone, cep, street, number, complement, neighborhood, city, state, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.Name, strings.ToLower(strings.TrimSpace(c.Email)), c.PasswordHash,
		c.Phone, c.CEP, c.Street, c.Number, database.NullIfEmpty(c.Complement),
		c.Neighborhood, c.City, c.State, ts, ts,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, database.ErrConflict
		}
		return nil, err
	}
	id, _ := res.LastInsertId()
	out := *c
	out.ID = id
	return &out, nil
}

func (r *AuthRepository) ClientByEmail(ctx context.Context, email string) (*domain.Client, error) {
	row := r.db.SQL.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, phone, cep, street, number, complement, neighborhood, city, state, created_at, updated_at
		 FROM clients WHERE email = ?`, strings.ToLower(strings.TrimSpace(email)),
	)
	return scanClient(row)
}

func (r *AuthRepository) ClientByID(ctx context.Context, id int64) (*domain.Client, error) {
	row := r.db.SQL.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, phone, cep, street, number, complement, neighborhood, city, state, created_at, updated_at
		 FROM clients WHERE id = ?`, id,
	)
	return scanClient(row)
}

func scanClient(scanner database.RowScanner) (*domain.Client, error) {
	var c domain.Client
	var comp sql.NullString
	var created, updated string
	if err := scanner.Scan(&c.ID, &c.Name, &c.Email, &c.PasswordHash, &c.Phone, &c.CEP, &c.Street, &c.Number,
		&comp, &c.Neighborhood, &c.City, &c.State, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, database.ErrNotFound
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