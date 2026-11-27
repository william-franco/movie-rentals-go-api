package service

import (
	"context"
	"testing"
	"time"

	"github.com/william-franco/movie-rentals-go-api/internal/domain"
	"github.com/william-franco/movie-rentals-go-api/internal/dto"
	"github.com/william-franco/movie-rentals-go-api/internal/store"
)

func TestRentals_ReturnWithFine(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("FINE_PER_DAY_CENTS", "500")
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	fixed := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	ctx := context.Background()
	user, _ := st.CreateUser(ctx, "Ana", "a@test.com", "hash", fixed)
	movies := NewMoviesService(st)
	mResp, _ := movies.Create(ctx, user.ID, dto.CreateMovieRequest{Title: "Film", Director: "Dir"})

	svc := NewRentalsService(st, st)
	svc.now = func() time.Time { return fixed }
	rental, err := svc.Create(ctx, user.ID, dto.CreateRentalRequest{
		MovieID: mResp.ID, PriceCents: 1000, DueDate: "2026-11-28",
	})
	if err != nil {
		t.Fatal(err)
	}

	svc.now = func() time.Time { return time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC) }
	out, err := svc.Return(ctx, user.ID, rental.ID, dto.ReturnRentalRequest{ReturnedAt: "2026-11-30"})
	if err != nil {
		t.Fatal(err)
	}
	if out.FineCents != 1000 {
		t.Fatalf("fine=%d want 1000", out.FineCents)
	}
	if out.Status != "returned" {
		t.Fatal(out.Status)
	}
}

func TestRentals_ReturnOnTime(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	st, _ := store.Open(":memory:")
	defer st.Close()
	fixed := time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)
	ctx := context.Background()
	user, _ := st.CreateUser(ctx, "B", "b@test.com", "h", fixed)
	mov, _ := st.CreateMovie(ctx, &domain.Movie{
		Title: "T", Director: "D", CreatedByUserID: user.ID, CreatedAt: fixed, UpdatedAt: fixed,
	})
	svc := NewRentalsService(st, st)
	svc.now = func() time.Time { return fixed }
	r, _ := svc.Create(ctx, user.ID, dto.CreateRentalRequest{MovieID: mov.ID, PriceCents: 500, DueDate: "2026-11-28"})
	out, err := svc.Return(ctx, user.ID, r.ID, dto.ReturnRentalRequest{ReturnedAt: "2026-11-28"})
	if err != nil || out.FineCents != 0 {
		t.Fatalf("err=%v fine=%d", err, out.FineCents)
	}
}

func TestRentals_ForbiddenReturn(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	st, _ := store.Open(":memory:")
	defer st.Close()
	fixed := time.Now()
	ctx := context.Background()
	u1, _ := st.CreateUser(ctx, "1", "1@test.com", "h", fixed)
	u2, _ := st.CreateUser(ctx, "2", "2@test.com", "h", fixed)
	mov, _ := st.CreateMovie(ctx, &domain.Movie{Title: "T", Director: "D", CreatedByUserID: u1.ID, CreatedAt: fixed, UpdatedAt: fixed})
	svc := NewRentalsService(st, st)
	due := fixed.Add(48 * time.Hour).Format("2006-01-02")
	r, _ := svc.Create(ctx, u1.ID, dto.CreateRentalRequest{MovieID: mov.ID, PriceCents: 1, DueDate: due})
	_, err := svc.Return(ctx, u2.ID, r.ID, dto.ReturnRentalRequest{})
	if err != ErrForbidden {
		t.Fatalf("got %v", err)
	}
}