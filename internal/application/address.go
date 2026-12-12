package application

import (
	"errors"

	"github.com/william-franco/movie-rentals-go-api/internal/application/dto"
	"github.com/william-franco/movie-rentals-go-api/internal/ports"
)

// AddressService resolves CEP to address JSON.
type AddressService struct {
	lookup ports.AddressLookup
}

// NewAddressService returns AddressService.
func NewAddressService(lookup ports.AddressLookup) *AddressService {
	return &AddressService{lookup: lookup}
}

// LookupByCEP returns address data for a CEP.
func (s *AddressService) LookupByCEP(cep string) (*dto.AddressResponse, error) {
	addr, err := s.lookup.Lookup(cep)
	if err != nil {
		if errors.Is(err, ports.ErrAddressNotFound) {
			return nil, ports.ErrAddressNotFound
		}
		return nil, err
	}
	return &dto.AddressResponse{
		CEP: addr.CEP, Street: addr.Street, Neighborhood: addr.Neighborhood,
		City: addr.City, State: addr.State,
	}, nil
}