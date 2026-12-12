package application

import (
	"context"
	"testing"
	"time"

	"github.com/william-franco/movie-rentals-go-api/internal/application/dto"
	"github.com/william-franco/movie-rentals-go-api/internal/domain"
	"github.com/william-franco/movie-rentals-go-api/internal/infrastructure/database"
	"github.com/william-franco/movie-rentals-go-api/internal/infrastructure/persistence"
)

func TestRentals_ReturnWithFine(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	fixed := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	ctx := context.Background()
	authRepo := persistence.NewAuthRepository(db)
	client, _ := authRepo.CreateClient(ctx, &domain.Client{
		Name: "A", Email: "a@t.com", PasswordHash: "h", Phone: "1", CEP: "01310100",
		Street: "S", Number: "1", Neighborhood: "N", City: "C", State: "SP",
		CreatedAt: fixed, UpdatedAt: fixed,
	})
	moviesRepo := persistence.NewMovieRepository(db)
	mov, _ := moviesRepo.CreateMovie(ctx, &domain.Movie{
		Title: "F", Director: "D", CreatedByAdminID: 1, CreatedAt: fixed, UpdatedAt: fixed,
	})
	rentalsRepository := persistence.NewRentalRepository(db)
	svc := NewRentalsService(rentalsRepository, moviesRepo, 500, true)
	svc.now = func() time.Time { return fixed }
	rental, _ := svc.Create(ctx, client.ID, dto.CreateRentalRequest{MovieID: mov.ID, PriceCents: 100, DueDate: "2026-11-28"})
	svc.now = func() time.Time { return time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC) }
	out, err := svc.Return(ctx, client.ID, rental.ID, dto.ReturnRentalRequest{ReturnedAt: "2026-11-30"})
	if err != nil || out.FineCents != 1000 {
		t.Fatalf("err=%v fine=%d", err, out.FineCents)
	}
}