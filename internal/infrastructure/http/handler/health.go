package handler

import (
	"net/http"

	"github.com/william-franco/movie-rentals-go-api/internal/infrastructure/http/httputil"
	"github.com/william-franco/movie-rentals-go-api/internal/application/dto"
)

// HealthHandler serves liveness checks.
type HealthHandler struct{}

// Get handles GET /health.
//
// @Summary      Liveness check
// @Description  Returns API health status
// @Tags         health
// @Produce      json
// @Success      200  {object}  dto.HealthResponse
// @Router       /health [get]
func (h *HealthHandler) Get(w http.ResponseWriter, _ *http.Request) {
	httputil.WriteJSON(w, http.StatusOK, dto.HealthResponse{Status: "ok"})
}