package service

import (
	"context"
	"testing"
	"time"

	"github.com/william-franco/movie-rentals-go-api/internal/common/database"
	"github.com/william-franco/movie-rentals-go-api/internal/features/auth/model"
	"github.com/william-franco/movie-rentals-go-api/internal/features/auth/repository"
	moviesmodel "github.com/william-franco/movie-rentals-go-api/internal/features/movies/model"
	moviesrepo "github.com/william-franco/movie-rentals-go-api/internal/features/movies/repository"
	rentalsdto "github.com/william-franco/movie-rentals-go-api/internal/features/rentals/dto"
	rentalsrepo "github.com/william-franco/movie-rentals-go-api/internal/features/rentals/repository"
)

func TestRentals_ReturnWithFine(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("FINE_PER_DAY_CENTS", "500")
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	fixed := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	ctx := context.Background()
	authRepo := repository.New(db)
	client, _ := authRepo.CreateClient(ctx, &model.Client{
		Name: "A", Email: "a@t.com", PasswordHash: "h", Phone: "1", CEP: "01310100",
		Street: "S", Number: "1", Neighborhood: "N", City: "C", State: "SP",
		CreatedAt: fixed, UpdatedAt: fixed,
	})
	moviesRepo := moviesrepo.New(db)
	mov, _ := moviesRepo.CreateMovie(ctx, &moviesmodel.Movie{
		Title: "F", Director: "D", CreatedByAdminID: 1, CreatedAt: fixed, UpdatedAt: fixed,
	})
	rentalsRepository := rentalsrepo.New(db)
	svc := NewRentalsService(rentalsRepository, moviesRepo)
	svc.now = func() time.Time { return fixed }
	rental, _ := svc.Create(ctx, client.ID, rentalsdto.CreateRentalRequest{MovieID: mov.ID, PriceCents: 100, DueDate: "2026-11-28"})
	svc.now = func() time.Time { return time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC) }
	out, err := svc.Return(ctx, client.ID, rental.ID, rentalsdto.ReturnRentalRequest{ReturnedAt: "2026-11-30"})
	if err != nil || out.FineCents != 1000 {
		t.Fatalf("err=%v fine=%d", err, out.FineCents)
	}
}