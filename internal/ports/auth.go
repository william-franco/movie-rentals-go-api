package ports

import (
	"context"

	"github.com/william-franco/movie-rentals-go-api/internal/domain"
)

// AdminReader loads admin accounts for login.
type AdminReader interface {
	AdminByEmail(ctx context.Context, email string) (*domain.Admin, error)
}

// ClientWriter creates client accounts.
type ClientWriter interface {
	CreateClient(ctx context.Context, c *domain.Client) (*domain.Client, error)
}

// ClientReader loads clients by email or ID.
type ClientReader interface {
	ClientByEmail(ctx context.Context, email string) (*domain.Client, error)
	ClientByID(ctx context.Context, id int64) (*domain.Client, error)
}