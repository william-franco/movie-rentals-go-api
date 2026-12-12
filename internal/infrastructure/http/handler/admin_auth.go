package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/william-franco/movie-rentals-go-api/internal/application"
	"github.com/william-franco/movie-rentals-go-api/internal/application/dto"
	"github.com/william-franco/movie-rentals-go-api/internal/domain"
	"github.com/william-franco/movie-rentals-go-api/internal/infrastructure/http/httputil"
)

// AdminAuthHandler serves admin login.
type AdminAuthHandler struct {
	svc *application.AdminAuthService
}

// NewAdminAuthHandler returns AdminAuthHandler.
func NewAdminAuthHandler(svc *application.AdminAuthService) *AdminAuthHandler {
	return &AdminAuthHandler{svc: svc}
}

// Login handles POST /api/v1/auth/admin/login.
//
// @Summary      Admin login
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body  dto.LoginRequest  true  "Credentials"
// @Success      200   {object}  dto.AuthResponse
// @Failure      401   {object}  httputil.ErrorResponse
// @Router       /auth/admin/login [post]
func (h *AdminAuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid json")
		return
	}
	resp, err := h.svc.Login(r.Context(), req)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredentials) || errors.Is(err, domain.ErrInvalidInput) {
			httputil.WriteError(w, http.StatusUnauthorized, "invalid credentials")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}