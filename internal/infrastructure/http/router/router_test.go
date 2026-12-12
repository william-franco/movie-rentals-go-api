package router_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/william-franco/movie-rentals-go-api/internal/app"
	"github.com/william-franco/movie-rentals-go-api/internal/application"
	"github.com/william-franco/movie-rentals-go-api/internal/application/dto"
	infraauth "github.com/william-franco/movie-rentals-go-api/internal/infrastructure/auth"
	"github.com/william-franco/movie-rentals-go-api/internal/infrastructure/database"
	"github.com/william-franco/movie-rentals-go-api/internal/infrastructure/persistence"
	"github.com/william-franco/movie-rentals-go-api/internal/ports"
)

type mockCEP struct{}

func (mockCEP) Lookup(string) (*ports.Address, error) {
	return &ports.Address{CEP: "01310100", Street: "Rua", Neighborhood: "B", City: "SP", State: "SP"}, nil
}

func TestBuild_Swagger_Development(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("ADMIN_EMAIL", "a@b.com")
	t.Setenv("ADMIN_PASSWORD", "pass123456")
	db, _ := database.Open(":memory:")
	defer db.Close()
	r := app.BuildRouterWithCEP(db, mockCEP{})
	req := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestRentals_CreateUnauthorized(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	db, _ := database.Open(":memory:")
	defer db.Close()
	r := app.BuildRouterWithCEP(db, mockCEP{})
	body, _ := json.Marshal(dto.CreateRentalRequest{MovieID: 1, PriceCents: 100, DueDate: "2099-01-01"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/rentals", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("code %d", rec.Code)
	}
}

func TestBuild_AdminMovieClientRent(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("ADMIN_EMAIL", "admin@test.com")
	t.Setenv("ADMIN_PASSWORD", "admin123456")
	db, _ := database.Open(":memory:")
	defer db.Close()
	r := app.BuildRouterWithCEP(db, mockCEP{})

	authRepo := persistence.NewAuthRepository(db)
	tokens := infraauth.NewJWTIssuer()
	adminSvc := application.NewAdminAuthService(authRepo, tokens)
	adm, _ := adminSvc.Login(context.Background(), dto.LoginRequest{Email: "admin@test.com", Password: "admin123456"})

	movBody, _ := json.Marshal(dto.CreateMovieRequest{Title: "M", Director: "D"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/movies", bytes.NewReader(movBody))
	req.Header.Set("Authorization", "Bearer "+adm.Token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create movie %d", rec.Code)
	}

	clientSvc := application.NewClientAuthService(authRepo, authRepo, mockCEP{}, tokens)
	cli, _ := clientSvc.Register(context.Background(), dto.ClientRegisterRequest{
		Name: "C", Email: "c@t.com", Password: "secret12", Phone: "11", CEP: "01310100", Number: "1",
	})

	due := time.Now().UTC().Add(48 * time.Hour).Format("2006-01-02")
	rentBody, _ := json.Marshal(dto.CreateRentalRequest{MovieID: 1, PriceCents: 500, DueDate: due})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/rentals", bytes.NewReader(rentBody))
	req.Header.Set("Authorization", "Bearer "+cli.Token)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("rental %d %s", rec.Code, rec.Body.String())
	}
}