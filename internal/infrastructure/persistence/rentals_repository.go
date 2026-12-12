package persistence

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/william-franco/movie-rentals-go-api/internal/infrastructure/database"
	"github.com/william-franco/movie-rentals-go-api/internal/ports"
	"github.com/william-franco/movie-rentals-go-api/internal/domain"
)

// RentalRepository persists rentals.
type RentalRepository struct {
	db *database.DB
}

var _ ports.RentalRepository = (*RentalRepository)(nil)

// NewRentalRepository returns RentalRepository.
func NewRentalRepository(db *database.DB) *RentalRepository {
	return &RentalRepository{db: db}
}

func (r *RentalRepository) CreateRental(ctx context.Context, rental *domain.Rental) (*domain.Rental, error) {
	ts := rental.CreatedAt.UTC().Format(time.RFC3339)
	tsUp := rental.UpdatedAt.UTC().Format(time.RFC3339)
	res, err := r.db.SQL.ExecContext(ctx,
		`INSERT INTO rentals (movie_id, rented_by_client_id, price_cents, due_date, returned_at, fine_cents, created_at, updated_at)
		 VALUES (?, ?, ?, ?, NULL, 0, ?, ?)`,
		rental.MovieID, rental.RentedByClientID, rental.PriceCents, rental.DueDate, ts, tsUp,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	out := *rental
	out.ID = id
	return &out, nil
}

func (r *RentalRepository) UpdateRentalReturn(ctx context.Context, id int64, returnedAt time.Time, fineCents int64, updatedAt time.Time) (*domain.Rental, error) {
	ts := returnedAt.UTC().Format(time.RFC3339)
	tsUp := updatedAt.UTC().Format(time.RFC3339)
	res, err := r.db.SQL.ExecContext(ctx,
		`UPDATE rentals SET returned_at = ?, fine_cents = ?, updated_at = ?
		 WHERE id = ? AND returned_at IS NULL`,
		ts, fineCents, tsUp, id,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		existing, e := r.RentalByID(ctx, id)
		if e != nil {
			return nil, e
		}
		if existing.ReturnedAt != nil {
			return nil, database.ErrConflict
		}
		return nil, database.ErrNotFound
	}
	return r.RentalByID(ctx, id)
}

func (r *RentalRepository) ListRentals(ctx context.Context, limit, offset int) ([]domain.Rental, error) {
	limit, offset = database.Paginate(limit, offset)
	rows, err := r.db.SQL.QueryContext(ctx,
		`SELECT id, movie_id, rented_by_client_id, price_cents, due_date, returned_at, fine_cents, created_at, updated_at
		 FROM rentals ORDER BY created_at DESC LIMIT ? OFFSET ?`, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.Rental
	for rows.Next() {
		rental, err := scanRentalRow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *rental)
	}
	return list, rows.Err()
}

func (r *RentalRepository) ListRentalsByClient(ctx context.Context, clientID int64, limit, offset int) ([]domain.Rental, error) {
	limit, offset = database.Paginate(limit, offset)
	rows, err := r.db.SQL.QueryContext(ctx,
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
		rental, err := scanRentalRow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *rental)
	}
	return list, rows.Err()
}

func (r *RentalRepository) RentalByID(ctx context.Context, id int64) (*domain.Rental, error) {
	row := r.db.SQL.QueryRowContext(ctx,
		`SELECT id, movie_id, rented_by_client_id, price_cents, due_date, returned_at, fine_cents, created_at, updated_at FROM rentals WHERE id = ?`, id,
	)
	return scanRentalRow(row)
}

func scanRentalRow(scanner database.RowScanner) (*domain.Rental, error) {
	var rental domain.Rental
	var returned sql.NullString
	var created, updated string
	if err := scanner.Scan(&rental.ID, &rental.MovieID, &rental.RentedByClientID, &rental.PriceCents, &rental.DueDate,
		&returned, &rental.FineCents, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, database.ErrNotFound
		}
		return nil, err
	}
	if returned.Valid {
		t, err := time.Parse(time.RFC3339, returned.String)
		if err != nil {
			return nil, fmt.Errorf("returned_at: %w", err)
		}
		rental.ReturnedAt = &t
	}
	var err error
	rental.CreatedAt, err = time.Parse(time.RFC3339, created)
	if err != nil {
		return nil, err
	}
	rental.UpdatedAt, err = time.Parse(time.RFC3339, updated)
	if err != nil {
		return nil, err
	}
	return &rental, nil
}