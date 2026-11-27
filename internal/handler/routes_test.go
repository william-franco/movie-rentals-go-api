package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/william-franco/movie-rentals-go-api/internal/store"
)

func TestNewRouter_Swagger_Development(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	st, _ := store.Open(":memory:")
	defer st.Close()
	r := NewRouter(st)
	req := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
}