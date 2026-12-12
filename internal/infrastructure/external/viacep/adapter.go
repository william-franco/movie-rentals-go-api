package viacep

import (
	"errors"

	"github.com/william-franco/movie-rentals-go-api/internal/ports"
)

// Adapter implements ports.AddressLookup using ViaCEP.
type Adapter struct {
	client *Client
}

// NewAdapter returns an Adapter with the default HTTP client.
func NewAdapter() *Adapter {
	return &Adapter{client: NewClient()}
}

var _ ports.AddressLookup = (*Adapter)(nil)

func (a *Adapter) Lookup(cep string) (*ports.Address, error) {
	addr, err := a.client.Lookup(cep)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ports.ErrAddressNotFound
		}
		return nil, err
	}
	return &ports.Address{
		CEP: addr.CEP, Street: addr.Street, Neighborhood: addr.Neighborhood,
		City: addr.City, State: addr.State,
	}, nil
}