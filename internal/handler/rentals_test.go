package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/william-franco/movie-rentals-go-api/internal/dto"
	"github.com/william-franco/movie-rentals-go-api/internal/store"
)

func testRouter(t *testing.T) http.Handler {
	t.Helper()
	t.Setenv("APP_ENV", "development")
	t.Setenv("FINE_PER_DAY_CENTS", "500")
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return NewRouter(st)
}

func registerToken(t *testing.T, r http.Handler) string {
	body, _ := json.Marshal(dto.RegisterRequest{Name: "Ana", Email: "ana@test.com", Password: "secret12"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	var resp dto.AuthResponse
	_ = json.NewDecoder(rec.Body).Decode(&resp)
	return resp.Token
}

func TestRentals_CreateUnauthorized(t *testing.T) {
	r := testRouter(t)
	body, _ := json.Marshal(dto.CreateRentalRequest{MovieID: 1, PriceCents: 100, DueDate: "2099-01-01"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/rentals", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("code %d", rec.Code)
	}
}

func TestRentals_Flow(t *testing.T) {
	r := testRouter(t)
	token := registerToken(t, r)
	movBody, _ := json.Marshal(dto.CreateMovieRequest{Title: "M", Director: "D"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/movies", bytes.NewReader(movBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	var mov dto.MovieResponse
	_ = json.NewDecoder(rec.Body).Decode(&mov)

	due := time.Now().UTC().Add(48 * time.Hour).Format("2006-01-02")
	rentBody, _ := json.Marshal(dto.CreateRentalRequest{MovieID: mov.ID, PriceCents: 999, DueDate: due})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/rentals", bytes.NewReader(rentBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("rental %d %s", rec.Code, rec.Body.String())
	}
}