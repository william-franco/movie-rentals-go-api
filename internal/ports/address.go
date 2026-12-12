package ports

import "errors"

var ErrAddressNotFound = errors.New("cep not found")

// Address is normalized postal data from an external lookup.
type Address struct {
	CEP          string
	Street       string
	Neighborhood string
	City         string
	State        string
}

// AddressLookup resolves a CEP to an address.
type AddressLookup interface {
	Lookup(cep string) (*Address, error)
}