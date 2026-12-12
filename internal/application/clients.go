package application

import (
	"context"
	"errors"
	"time"

	"github.com/william-franco/movie-rentals-go-api/internal/application/dto"
	"github.com/william-franco/movie-rentals-go-api/internal/infrastructure/database"
	"github.com/william-franco/movie-rentals-go-api/internal/ports"
)

// ClientsService exposes client profile.
type ClientsService struct {
	clients ports.ClientReader
}

// NewClientsService returns ClientsService.
func NewClientsService(clients ports.ClientReader) *ClientsService {
	return &ClientsService{clients: clients}
}

func (s *ClientsService) Me(ctx context.Context, clientID int64) (*dto.ClientProfileResponse, error) {
	c, err := s.clients.ClientByID(ctx, clientID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return nil, database.ErrNotFound
		}
		return nil, err
	}
	return &dto.ClientProfileResponse{
		ID: c.ID, Name: c.Name, Email: c.Email, Phone: c.Phone,
		CEP: c.CEP, Street: c.Street, Number: c.Number, Complement: c.Complement,
		Neighborhood: c.Neighborhood, City: c.City, State: c.State,
		CreatedAt: c.CreatedAt.UTC().Format(time.RFC3339),
	}, nil
}