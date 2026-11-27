package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/william-franco/movie-rentals-go-api/internal/dto"
	"github.com/william-franco/movie-rentals-go-api/internal/integration/viacep"
	"github.com/william-franco/movie-rentals-go-api/internal/service"
	"github.com/william-franco/movie-rentals-go-api/internal/store"
)

type mockCEP struct{}

func (mockCEP) Lookup(string) (*viacep.Address, error) {
	return &viacep.Address{CEP: "01310100", Street: "R", Neighborhood: "B", City: "SP", State: "SP"}, nil
}

func TestRentals_CreateUnauthorized(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	st, _ := store.Open(":memory:")
	defer st.Close()
	r := NewRouter(st)
	body, _ := json.Marshal(dto.CreateRentalRequest{MovieID: 1, PriceCents: 100, DueDate: "2099-01-01"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/rentals", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("code %d", rec.Code)
	}
}

func TestRentals_AdminMovieClientRent(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("ADMIN_EMAIL", "admin@test.com")
	t.Setenv("ADMIN_PASSWORD", "admin123456")
	st, _ := store.Open(":memory:")
	defer st.Close()
	r := NewRouter(st)
	adminSvc := service.NewAdminAuthService(st)
	adm, _ := adminSvc.Login(context.Background(), dto.LoginRequest{Email: "admin@test.com", Password: "admin123456"})
	movBody, _ := json.Marshal(dto.CreateMovieRequest{Title: "M", Director: "D"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/movies", bytes.NewReader(movBody))
	req.Header.Set("Authorization", "Bearer "+adm.Token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	clientSvc := service.NewClientAuthService(st, mockCEP{})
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