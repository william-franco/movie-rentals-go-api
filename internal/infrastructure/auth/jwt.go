package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/william-franco/movie-rentals-go-api/internal/infrastructure/config"
	"github.com/william-franco/movie-rentals-go-api/internal/ports"
)

// JWTIssuer signs access tokens with HS256.
type JWTIssuer struct{}

// NewJWTIssuer returns JWTIssuer.
func NewJWTIssuer() *JWTIssuer {
	return &JWTIssuer{}
}

var _ ports.TokenIssuer = (*JWTIssuer)(nil)

func (JWTIssuer) Issue(userID int64, role string, now time.Time) (string, error) {
	secret := config.JWTSecret()
	if secret == "" {
		return "", fmt.Errorf("jwt secret not set")
	}
	claims := jwt.MapClaims{
		"sub":  fmt.Sprintf("%d", userID),
		"role": role,
		"exp":  now.Add(24 * time.Hour).Unix(),
		"iat":  now.Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}