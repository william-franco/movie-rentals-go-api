package application

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/william-franco/movie-rentals-go-api/internal/application/dto"
	"github.com/william-franco/movie-rentals-go-api/internal/domain"
	"github.com/william-franco/movie-rentals-go-api/internal/infrastructure/database"
	"github.com/william-franco/movie-rentals-go-api/internal/ports"
)

// RentalsService handles rentals and fines.
type RentalsService struct {
	store           ports.RentalRepository
	movies          ports.MovieRepository
	finePerDayCents int64
	fineConfigured  bool
	now             func() time.Time
}

// NewRentalsService returns RentalsService.
func NewRentalsService(store ports.RentalRepository, movies ports.MovieRepository, finePerDayCents int64, fineConfigured bool) *RentalsService {
	return &RentalsService{
		store:           store,
		movies:          movies,
		finePerDayCents: finePerDayCents,
		fineConfigured:  fineConfigured,
		now:             time.Now,
	}
}

func (s *RentalsService) Create(ctx context.Context, clientID int64, req dto.CreateRentalRequest) (*dto.RentalResponse, error) {
	if req.MovieID <= 0 || req.PriceCents < 0 {
		return nil, domain.ErrInvalidInput
	}
	if _, err := domain.ParseDate(req.DueDate); err != nil {
		return nil, domain.ErrInvalidInput
	}
	today := dateOnlyUTC(s.now())
	due, _ := domain.ParseDate(req.DueDate)
	if due.Before(today) {
		return nil, domain.ErrInvalidInput
	}
	if _, err := s.movies.MovieByID(ctx, req.MovieID); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return nil, database.ErrNotFound
		}
		return nil, err
	}
	now := s.now()
	r := &domain.Rental{
		MovieID: req.MovieID, RentedByClientID: clientID,
		PriceCents: req.PriceCents, DueDate: domain.NormalizeDateString(req.DueDate),
		CreatedAt: now, UpdatedAt: now,
	}
	created, err := s.store.CreateRental(ctx, r)
	if err != nil {
		return nil, err
	}
	resp := s.rentalToDTO(created)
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
		out = append(out, s.rentalToDTO(&items[i]))
	}
	return &dto.RentalListResponse{Items: out, Limit: limit, Offset: offset}, nil
}

func (s *RentalsService) GetByID(ctx context.Context, id int64) (*dto.RentalResponse, error) {
	r, err := s.store.RentalByID(ctx, id)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return nil, database.ErrNotFound
		}
		return nil, err
	}
	resp := s.rentalToDTO(r)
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
		out = append(out, s.rentalToDTO(&items[i]))
	}
	return &dto.RentalListResponse{Items: out, Limit: limit, Offset: offset}, nil
}

func (s *RentalsService) Return(ctx context.Context, clientID, rentalID int64, req dto.ReturnRentalRequest) (*dto.RentalResponse, error) {
	r, err := s.store.RentalByID(ctx, rentalID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return nil, database.ErrNotFound
		}
		return nil, err
	}
	if r.RentedByClientID != clientID {
		return nil, ErrForbidden
	}
	if r.ReturnedAt != nil {
		return nil, database.ErrConflict
	}
	var returnDate time.Time
	if strings.TrimSpace(req.ReturnedAt) == "" {
		returnDate = dateOnlyUTC(s.now())
	} else {
		returnDate, err = domain.ParseDate(req.ReturnedAt)
		if err != nil {
			return nil, domain.ErrInvalidInput
		}
	}
	if !s.fineConfigured {
		return nil, ErrFineNotConfigured
	}
	fine, err := domain.FineCents(r.DueDate, returnDate, s.finePerDayCents)
	if err != nil {
		return nil, err
	}
	updated, err := s.store.UpdateRentalReturn(ctx, rentalID, returnDate, fine, s.now())
	if err != nil {
		return nil, err
	}
	resp := s.rentalToDTO(updated)
	return &resp, nil
}

func (s *RentalsService) rentalToDTO(r *domain.Rental) dto.RentalResponse {
	resp := dto.RentalResponse{
		ID: r.ID, MovieID: r.MovieID, RentedByClientID: r.RentedByClientID,
		PriceCents: r.PriceCents, DueDate: r.DueDate, FineCents: r.FineCents,
		CreatedAt: r.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: r.UpdatedAt.UTC().Format(time.RFC3339),
	}
	if r.ReturnedAt != nil {
		resp.Status = "returned"
		resp.ReturnedAt = r.ReturnedAt.UTC().Format(time.RFC3339)
	} else {
		resp.Status = "open"
		today := dateOnlyUTC(s.now())
		due, err := time.Parse("2006-01-02", r.DueDate)
		if err == nil && today.After(dateOnlyUTC(due)) {
			resp.Overdue = true
			if s.fineConfigured {
				if proj, err := domain.FineCents(r.DueDate, today, s.finePerDayCents); err == nil {
					resp.ProjectedFineCents = proj
				}
			}
		}
	}
	return resp
}

func dateOnlyUTC(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
}