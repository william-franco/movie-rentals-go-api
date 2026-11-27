package handler

import (
	"net/http"
	"strconv"

	appmiddleware "github.com/william-franco/movie-rentals-go-api/internal/middleware"
	"github.com/william-franco/movie-rentals-go-api/internal/dto"
	"github.com/william-franco/movie-rentals-go-api/internal/service"
)

var _ dto.ClientProfileResponse
var _ dto.RentalListResponse

type ClientsHandler struct {
	clients  *service.ClientsService
	rentals  *service.RentalsService
}

func NewClientsHandler(clients *service.ClientsService, rentals *service.RentalsService) *ClientsHandler {
	return &ClientsHandler{clients: clients, rentals: rentals}
}

func (h *ClientsHandler) Me(w http.ResponseWriter, r *http.Request) {
	id, ok := appmiddleware.ClientIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	resp, err := h.clients.Me(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *ClientsHandler) MyRentals(w http.ResponseWriter, r *http.Request) {
	id, ok := appmiddleware.ClientIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	resp, err := h.rentals.ListByClient(r.Context(), id, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}
