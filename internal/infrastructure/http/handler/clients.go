package handler

import (
	"net/http"
	"strconv"

	"github.com/william-franco/movie-rentals-go-api/internal/application"
	"github.com/william-franco/movie-rentals-go-api/internal/application/dto"
	"github.com/william-franco/movie-rentals-go-api/internal/infrastructure/http/httputil"
	appmiddleware "github.com/william-franco/movie-rentals-go-api/internal/infrastructure/http/middleware"
)

var (
	_ dto.ClientProfileResponse
	_ dto.RentalListResponse
)

// ClientsHandler serves client profile and rental history.
type ClientsHandler struct {
	clients *application.ClientsService
	rentals *application.RentalsService
}

// NewClientsHandler returns ClientsHandler.
func NewClientsHandler(clients *application.ClientsService, rentals *application.RentalsService) *ClientsHandler {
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
// @Success      200  {object}  dto.RentalListResponse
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