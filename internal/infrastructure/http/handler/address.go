package handler

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/william-franco/movie-rentals-go-api/internal/application"
	"github.com/william-franco/movie-rentals-go-api/internal/application/dto"
	"github.com/william-franco/movie-rentals-go-api/internal/infrastructure/http/httputil"
	"github.com/william-franco/movie-rentals-go-api/internal/ports"
)

var (
	_ dto.AddressResponse
)

// AddressHandler serves CEP lookup.
type AddressHandler struct {
	svc *application.AddressService
}

// NewAddressHandler returns AddressHandler.
func NewAddressHandler(svc *application.AddressService) *AddressHandler {
	return &AddressHandler{svc: svc}
}

// GetByCEP handles GET /api/v1/address/cep/{cep}.
//
// @Summary      Lookup address by CEP
// @Tags         address
// @Produce      json
// @Param        cep  path  string  true  "CEP"
// @Success      200  {object}  dto.AddressResponse
// @Failure      404  {object}  httputil.ErrorResponse
// @Router       /address/cep/{cep} [get]
func (h *AddressHandler) GetByCEP(w http.ResponseWriter, r *http.Request) {
	cep := chi.URLParam(r, "cep")
	addr, err := h.svc.LookupByCEP(cep)
	if err != nil {
		if errors.Is(err, ports.ErrAddressNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "cep not found")
			return
		}
		httputil.WriteError(w, http.StatusBadRequest, "invalid cep")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, addr)
}