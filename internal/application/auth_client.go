package application

import (
	"context"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/william-franco/movie-rentals-go-api/internal/application/dto"
	"github.com/william-franco/movie-rentals-go-api/internal/domain"
	"github.com/william-franco/movie-rentals-go-api/internal/infrastructure/database"
	"github.com/william-franco/movie-rentals-go-api/internal/ports"
)

// ClientAuthService handles client register/login.
type ClientAuthService struct {
	clients ports.ClientWriter
	reader  ports.ClientReader
	cep     ports.AddressLookup
	tokens  ports.TokenIssuer
	now     func() time.Time
}

// NewClientAuthService returns ClientAuthService.
func NewClientAuthService(clients ports.ClientWriter, reader ports.ClientReader, cep ports.AddressLookup, tokens ports.TokenIssuer) *ClientAuthService {
	return &ClientAuthService{clients: clients, reader: reader, cep: cep, tokens: tokens, now: time.Now}
}

func (s *ClientAuthService) Register(ctx context.Context, req dto.ClientRegisterRequest) (*dto.AuthResponse, error) {
	name := strings.TrimSpace(req.Name)
	email := strings.TrimSpace(req.Email)
	phone := strings.TrimSpace(req.Phone)
	number := strings.TrimSpace(req.Number)
	if name == "" || email == "" || len(req.Password) < 6 || phone == "" || number == "" || req.CEP == "" {
		return nil, domain.ErrInvalidInput
	}
	addr, err := s.cep.Lookup(req.CEP)
	if err != nil {
		if errors.Is(err, ports.ErrAddressNotFound) {
			return nil, domain.ErrInvalidInput
		}
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	now := s.now()
	c := &domain.Client{
		Name: name, Email: email, PasswordHash: string(hash),
		Phone: phone, CEP: addr.CEP, Street: addr.Street, Number: number,
		Complement:   strings.TrimSpace(req.Complement),
		Neighborhood: addr.Neighborhood, City: addr.City, State: addr.State,
		CreatedAt: now, UpdatedAt: now,
	}
	client, err := s.clients.CreateClient(ctx, c)
	if err != nil {
		if errors.Is(err, database.ErrConflict) {
			return nil, database.ErrConflict
		}
		return nil, err
	}
	token, err := s.tokens.Issue(client.ID, RoleClient, now)
	if err != nil {
		return nil, err
	}
	return &dto.AuthResponse{Token: token, Role: RoleClient, User: clientProfile(client)}, nil
}

func (s *ClientAuthService) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error) {
	email := strings.TrimSpace(req.Email)
	if email == "" || req.Password == "" {
		return nil, domain.ErrInvalidInput
	}
	client, err := s.reader.ClientByEmail(ctx, email)
	if err != nil {
		return nil, domain.ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(client.PasswordHash), []byte(req.Password)); err != nil {
		return nil, domain.ErrInvalidCredentials
	}
	token, err := s.tokens.Issue(client.ID, RoleClient, s.now())
	if err != nil {
		return nil, err
	}
	return &dto.AuthResponse{Token: token, Role: RoleClient, User: clientProfile(client)}, nil
}

func clientProfile(c *domain.Client) dto.UserProfile {
	return dto.UserProfile{ID: c.ID, Name: c.Name, Email: c.Email, CreatedAt: c.CreatedAt.UTC().Format(time.RFC3339)}
}