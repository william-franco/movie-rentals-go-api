package application

import (
	"context"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/william-franco/movie-rentals-go-api/internal/application/dto"
	"github.com/william-franco/movie-rentals-go-api/internal/domain"
	"github.com/william-franco/movie-rentals-go-api/internal/ports"
)

// AdminAuthService handles admin login.
type AdminAuthService struct {
	admins ports.AdminReader
	tokens ports.TokenIssuer
	now    func() time.Time
}

// NewAdminAuthService returns AdminAuthService.
func NewAdminAuthService(admins ports.AdminReader, tokens ports.TokenIssuer) *AdminAuthService {
	return &AdminAuthService{admins: admins, tokens: tokens, now: time.Now}
}

func (s *AdminAuthService) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error) {
	email := strings.TrimSpace(req.Email)
	if email == "" || req.Password == "" {
		return nil, domain.ErrInvalidInput
	}
	admin, err := s.admins.AdminByEmail(ctx, email)
	if err != nil {
		return nil, domain.ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(req.Password)); err != nil {
		return nil, domain.ErrInvalidCredentials
	}
	token, err := s.tokens.Issue(admin.ID, RoleAdmin, s.now())
	if err != nil {
		return nil, err
	}
	return &dto.AuthResponse{
		Token: token,
		Role:  RoleAdmin,
		User:  dto.UserProfile{ID: admin.ID, Name: admin.Name, Email: admin.Email},
	}, nil
}