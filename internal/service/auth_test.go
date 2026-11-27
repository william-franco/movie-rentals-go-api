package service

import (
	"context"
	"testing"

	"github.com/william-franco/movie-rentals-go-api/internal/dto"
	"github.com/william-franco/movie-rentals-go-api/internal/store"
)

func TestAuthService_RegisterLogin(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	svc := NewAuthService(st)
	ctx := context.Background()
	reg, err := svc.Register(ctx, dto.RegisterRequest{Name: "Ana", Email: "ana@test.com", Password: "secret12"})
	if err != nil || reg.Token == "" {
		t.Fatal(err)
	}
	_, err = svc.Login(ctx, dto.LoginRequest{Email: "ana@test.com", Password: "secret12"})
	if err != nil {
		t.Fatal(err)
	}
}