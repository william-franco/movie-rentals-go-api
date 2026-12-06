package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/william-franco/movie-rentals-go-api/internal/common/database"
	"github.com/william-franco/movie-rentals-go-api/internal/common/httputil"
	appmiddleware "github.com/william-franco/movie-rentals-go-api/internal/common/middleware"
	authservice "github.com/william-franco/movie-rentals-go-api/internal/features/auth/service"
	"github.com/william-franco/movie-rentals-go-api/internal/features/rentals/dto"
	rentalsservice "github.com/william-franco/movie-rentals-go-api/internal/features/rentals/service"
)

// RentalsHandler serves rental endpoints.
type RentalsHandler struct {
	svc *rentalsservice.RentalsService
}

// NewRentalsHandler returns RentalsHandler.
func NewRentalsHandler(svc *rentalsservice.RentalsService) *RentalsHandler {
	return &RentalsHandler{svc: svc}
}

// List handles GET /api/v1/rentals.
//
// @Summary      List rentals
// @Tags         rentals
// @Produce      json
// @Success      200  {object}  dto.RentalListResponse
// @Router       /rentals [get]
func (h *RentalsHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	resp, err := h.svc.List(r.Context(), limit, offset)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

// GetByID handles GET /api/v1/rentals/{id}.
//
// @Summary      Get rental by ID
// @Tags         rentals
// @Produce      json
// @Param        id   path  int  true  "Rental ID"
// @Success      200  {object}  dto.RentalResponse
// @Failure      404  {object}  httputil.ErrorResponse
// @Router       /rentals/{id} [get]
func (h *RentalsHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	resp, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "rental not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

// Create handles POST /api/v1/rentals.
//
// @Summary      Create rental
// @Tags         rentals
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body  dto.CreateRentalRequest  true  "Rental"
// @Success      201   {object}  dto.RentalResponse
// @Failure      400   {object}  httputil.ErrorResponse
// @Failure      401   {object}  httputil.ErrorResponse
// @Failure      404   {object}  httputil.ErrorResponse
// @Router       /rentals [post]
func (h *RentalsHandler) Create(w http.ResponseWriter, r *http.Request) {
	clientID, ok := appmiddleware.ClientIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req dto.CreateRentalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid json")
		return
	}
	resp, err := h.svc.Create(r.Context(), clientID, req)
	if err != nil {
		switch {
		case errors.Is(err, authservice.ErrInvalidInput):
			httputil.WriteError(w, http.StatusBadRequest, "invalid input")
		case errors.Is(err, database.ErrNotFound):
			httputil.WriteError(w, http.StatusNotFound, "movie not found")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, resp)
}

// Return handles POST /api/v1/rentals/{id}/return.
//
// @Summary      Return rental
// @Description  Computes fine when return date is after due_date
// @Tags         rentals
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path  int  true  "Rental ID"
// @Param        body  body  dto.ReturnRentalRequest  false  "Optional return date"
// @Success      200   {object}  dto.RentalResponse
// @Failure      400   {object}  httputil.ErrorResponse
// @Failure      403   {object}  httputil.ErrorResponse
// @Failure      404   {object}  httputil.ErrorResponse
// @Failure      409   {object}  httputil.ErrorResponse
// @Router       /rentals/{id}/return [post]
func (h *RentalsHandler) Return(w http.ResponseWriter, r *http.Request) {
	clientID, ok := appmiddleware.ClientIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req dto.ReturnRentalRequest
	if r.ContentLength > 0 {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}
	resp, err := h.svc.Return(r.Context(), clientID, id, req)
	if err != nil {
		switch {
		case errors.Is(err, authservice.ErrInvalidInput):
			httputil.WriteError(w, http.StatusBadRequest, "invalid input")
		case errors.Is(err, rentalsservice.ErrForbidden):
			httputil.WriteError(w, http.StatusForbidden, "forbidden")
		case errors.Is(err, database.ErrNotFound):
			httputil.WriteError(w, http.StatusNotFound, "rental not found")
		case errors.Is(err, database.ErrConflict):
			httputil.WriteError(w, http.StatusConflict, "already returned")
		case errors.Is(err, rentalsservice.ErrFineNotConfigured):
			httputil.WriteError(w, http.StatusInternalServerError, "fine not configured")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}