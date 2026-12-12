package application

import (
	"context"
	"testing"

	"github.com/william-franco/movie-rentals-go-api/internal/application/dto"
	infraauth "github.com/william-franco/movie-rentals-go-api/internal/infrastructure/auth"
	"github.com/william-franco/movie-rentals-go-api/internal/infrastructure/database"
	"github.com/william-franco/movie-rentals-go-api/internal/infrastructure/persistence"
	"github.com/william-franco/movie-rentals-go-api/internal/ports"
)

type mockCEP struct{}

func (mockCEP) Lookup(string) (*ports.Address, error) {
	return &ports.Address{CEP: "01310100", Street: "Av Paulista", Neighborhood: "Bela Vista", City: "São Paulo", State: "SP"}, nil
}

func TestAdminLogin(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("ADMIN_EMAIL", "admin@test.com")
	t.Setenv("ADMIN_PASSWORD", "admin123456")
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := persistence.NewAuthRepository(db)
	svc := NewAdminAuthService(repo, infraauth.NewJWTIssuer())
	resp, err := svc.Login(context.Background(), dto.LoginRequest{Email: "admin@test.com", Password: "admin123456"})
	if err != nil || resp.Role != RoleAdmin {
		t.Fatalf("err=%v role=%s", err, resp.Role)
	}
}

func TestClientRegisterLogin(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	db, _ := database.Open(":memory:")
	defer db.Close()
	repo := persistence.NewAuthRepository(db)
	tokens := infraauth.NewJWTIssuer()
	svc := NewClientAuthService(repo, repo, mockCEP{}, tokens)
	ctx := context.Background()
	reg, err := svc.Register(ctx, dto.ClientRegisterRequest{
		Name: "Ana", Email: "a@test.com", Password: "secret12", Phone: "11999999999",
		CEP: "01310100", Number: "100",
	})
	if err != nil {
		t.Fatal(err)
	}
	if reg.Role != RoleClient {
		t.Fatal(reg.Role)
	}
	_, err = svc.Login(ctx, dto.LoginRequest{Email: "a@test.com", Password: "secret12"})
	if err != nil {
		t.Fatal(err)
	}
}