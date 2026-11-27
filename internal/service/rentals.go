package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/william-franco/movie-rentals-go-api/internal/domain"
	"github.com/william-franco/movie-rentals-go-api/internal/dto"
	"github.com/william-franco/movie-rentals-go-api/internal/store"
)

// RentalStore is persistence for rentals.
type RentalStore interface {
	CreateRental(ctx context.Context, r *domain.Rental) (*domain.Rental, error)
	ListRentals(ctx context.Context, limit, offset int) ([]domain.Rental, error)
	ListRentalsByClient(ctx context.Context, clientID int64, limit, offset int) ([]domain.Rental, error)
	RentalByID(ctx context.Context, id int64) (*domain.Rental, error)
	UpdateRentalReturn(ctx context.Context, id int64, returnedAt time.Time, fineCents int64, updatedAt time.Time) (*domain.Rental, error)
}

// RentalsService handles rentals and fines.
type RentalsService struct {
	store RentalStore
	movies MovieStore
	now    func() time.Time
}

// NewRentalsService returns RentalsService.
func NewRentalsService(st RentalStore, movies MovieStore) *RentalsService {
	return &RentalsService{store: st, movies: movies, now: time.Now}
}

func (s *RentalsService) Create(ctx context.Context, clientID int64, req dto.CreateRentalRequest) (*dto.RentalResponse, error) {
	if req.MovieID <= 0 || req.PriceCents < 0 {
		return nil, ErrInvalidInput
	}
	if _, err := ParseDate(req.DueDate); err != nil {
		return nil, ErrInvalidInput
	}
	today := dateOnlyUTC(s.now())
	due, _ := ParseDate(req.DueDate)
	if due.Before(today) {
		return nil, ErrInvalidInput
	}
	if _, err := s.movies.MovieByID(ctx, req.MovieID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}
	now := s.now()
	r := &domain.Rental{
		MovieID: req.MovieID, RentedByClientID: clientID,
		PriceCents: req.PriceCents, DueDate: trimDate(req.DueDate),
		CreatedAt: now, UpdatedAt: now,
	}
	created, err := s.store.CreateRental(ctx, r)
	if err != nil {
		return nil, err
	}
	resp := rentalToDTO(created, s.now())
	return &resp, nil
}

func (s *RentalsService) List(ctx context.Context, limit, offset int) (*dto.RentalListResponse, error) {
	items, err := s.store.ListRentals(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 20
	}
	out := make([]dto.RentalResponse, 0, len(items))
	for i := range items {
		out = append(out, rentalToDTO(&items[i], s.now()))
	}
	return &dto.RentalListResponse{Items: out, Limit: limit, Offset: offset}, nil
}

func (s *RentalsService) GetByID(ctx context.Context, id int64) (*dto.RentalResponse, error) {
	r, err := s.store.RentalByID(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}
	resp := rentalToDTO(r, s.now())
	return &resp, nil
}

func (s *RentalsService) ListByClient(ctx context.Context, clientID int64, limit, offset int) (*dto.RentalListResponse, error) {
	items, err := s.store.ListRentalsByClient(ctx, clientID, limit, offset)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 20
	}
	out := make([]dto.RentalResponse, 0, len(items))
	for i := range items {
		out = append(out, rentalToDTO(&items[i], s.now()))
	}
	return &dto.RentalListResponse{Items: out, Limit: limit, Offset: offset}, nil
}

func (s *RentalsService) Return(ctx context.Context, clientID, rentalID int64, req dto.ReturnRentalRequest) (*dto.RentalResponse, error) {
	r, err := s.store.RentalByID(ctx, rentalID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}
	if r.RentedByClientID != clientID {
		return nil, ErrForbidden
	}
	if r.ReturnedAt != nil {
		return nil, store.ErrConflict
	}
	var returnDate time.Time
	if strings.TrimSpace(req.ReturnedAt) == "" {
		returnDate = dateOnlyUTC(s.now())
	} else {
		returnDate, err = ParseDate(req.ReturnedAt)
		if err != nil {
			return nil, ErrInvalidInput
		}
	}
	fine, err := FineCents(r.DueDate, returnDate)
	if err != nil {
		return nil, ErrFineNotConfigured
	}
	// store returned_at at start of return day as RFC3339
	retTS := returnDate
	updated, err := s.store.UpdateRentalReturn(ctx, rentalID, retTS, fine, s.now())
	if err != nil {
		return nil, err
	}
	resp := rentalToDTO(updated, s.now())
	return &resp, nil
}

func rentalToDTO(r *domain.Rental, now time.Time) dto.RentalResponse {
	resp := dto.RentalResponse{
		ID: r.ID, MovieID: r.MovieID, RentedByClientID: r.RentedByClientID,
		PriceCents: r.PriceCents, DueDate: r.DueDate, FineCents: r.FineCents,
		CreatedAt:  r.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:  r.UpdatedAt.UTC().Format(time.RFC3339),
	}
	if r.ReturnedAt != nil {
		resp.Status = "returned"
		resp.ReturnedAt = r.ReturnedAt.UTC().Format(time.RFC3339)
	} else {
		resp.Status = "open"
		today := dateOnlyUTC(now)
		due, err := time.Parse("2006-01-02", r.DueDate)
		if err == nil && today.After(dateOnlyUTC(due)) {
			resp.Overdue = true
			if proj, err := FineCents(r.DueDate, today); err == nil {
				resp.ProjectedFineCents = proj
			}
		}
	}
	return resp
}

// Exported for tests — validate due not before today
func ValidateDueDate(due string, now time.Time) error {
	d, err := ParseDate(due)
	if err != nil {
		return ErrInvalidInput
	}
	if d.Before(dateOnlyUTC(now)) {
		return fmt.Errorf("due in past")
	}
	return nil
}