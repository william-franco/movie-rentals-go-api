package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/william-franco/movie-rentals-go-api/internal/config"
	"github.com/william-franco/movie-rentals-go-api/internal/domain"
	"github.com/william-franco/movie-rentals-go-api/internal/dto"
	"github.com/william-franco/movie-rentals-go-api/internal/store"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidInput       = errors.New("invalid input")
	ErrForbidden          = errors.New("forbidden")
	ErrFineNotConfigured  = errors.New("fine not configured")
)

// UserStore is the persistence needed for auth.
type UserStore interface {
	CreateUser(ctx context.Context, name, email, passwordHash string, now time.Time) (*domain.User, error)
	UserByEmail(ctx context.Context, email string) (*domain.User, error)
}

// AuthService handles registration and login.
type AuthService struct {
	users UserStore
	now   func() time.Time
}

// NewAuthService returns AuthService.
func NewAuthService(users UserStore) *AuthService {
	return &AuthService{users: users, now: time.Now}
}

func (s *AuthService) Register(ctx context.Context, req dto.RegisterRequest) (*dto.AuthResponse, error) {
	name := strings.TrimSpace(req.Name)
	email := strings.TrimSpace(req.Email)
	password := req.Password
	if name == "" || email == "" || len(password) < 6 {
		return nil, ErrInvalidInput
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	now := s.now()
	user, err := s.users.CreateUser(ctx, name, email, string(hash), now)
	if err != nil {
		if errors.Is(err, store.ErrConflict) {
			return nil, store.ErrConflict
		}
		return nil, err
	}
	token, err := issueToken(user.ID, now)
	if err != nil {
		return nil, err
	}
	return &dto.AuthResponse{Token: token, User: profileFromUser(user)}, nil
}

func (s *AuthService) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error) {
	email := strings.TrimSpace(req.Email)
	if email == "" || req.Password == "" {
		return nil, ErrInvalidInput
	}
	user, err := s.users.UserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}
	token, err := issueToken(user.ID, s.now())
	if err != nil {
		return nil, err
	}
	return &dto.AuthResponse{Token: token, User: profileFromUser(user)}, nil
}

func issueToken(userID int64, now time.Time) (string, error) {
	secret := config.JWTSecret()
	if secret == "" {
		return "", fmt.Errorf("jwt secret not set")
	}
	claims := jwt.MapClaims{
		"sub": fmt.Sprintf("%d", userID),
		"exp": now.Add(24 * time.Hour).Unix(),
		"iat": now.Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

func profileFromUser(u *domain.User) dto.UserProfile {
	return dto.UserProfile{
		ID: u.ID, Name: u.Name, Email: u.Email,
		CreatedAt: u.CreatedAt.UTC().Format(time.RFC3339),
	}
}