package handler

import (
	"net/http"
	"strconv"

	"github.com/william-franco/movie-rentals-go-api/internal/common/httputil"
	appmiddleware "github.com/william-franco/movie-rentals-go-api/internal/common/middleware"
	"github.com/william-franco/movie-rentals-go-api/internal/features/clients/dto"
	clientsservice "github.com/william-franco/movie-rentals-go-api/internal/features/clients/service"
	rentalsdto "github.com/william-franco/movie-rentals-go-api/internal/features/rentals/dto"
	rentalsservice "github.com/william-franco/movie-rentals-go-api/internal/features/rentals/service"
)

var (
	_ dto.ClientProfileResponse
	_ rentalsdto.RentalListResponse
)

// ClientsHandler serves client profile and rental history.
type ClientsHandler struct {
	clients  *clientsservice.ClientsService
	rentals  *rentalsservice.RentalsService
}

// NewClientsHandler returns ClientsHandler.
func NewClientsHandler(clients *clientsservice.ClientsService, rentals *rentalsservice.RentalsService) *ClientsHandler {
	return &ClientsHandler{clients: clients, rentals: rentals}
}

// Me handles GET /api/v1/clients/me.
//
// @Summary      Client profile
// @Tags         clients
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  dto.ClientProfileResponse
// @Router       /clients/me [get]
func (h *ClientsHandler) Me(w http.ResponseWriter, r *http.Request) {
	id, ok := appmiddleware.ClientIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	resp, err := h.clients.Me(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

// MyRentals handles GET /api/v1/clients/me/rentals.
//
// @Summary      Rental history
// @Tags         clients
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  rentalsdto.RentalListResponse
// @Router       /clients/me/rentals [get]
func (h *ClientsHandler) MyRentals(w http.ResponseWriter, r *http.Request) {
	id, ok := appmiddleware.ClientIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	resp, err := h.rentals.ListByClient(r.Context(), id, limit, offset)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}