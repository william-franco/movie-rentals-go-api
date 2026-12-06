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
	"github.com/william-franco/movie-rentals-go-api/internal/features/movies/dto"
	moviesservice "github.com/william-franco/movie-rentals-go-api/internal/features/movies/service"
)

// MoviesHandler serves movie endpoints.
type MoviesHandler struct {
	svc *moviesservice.MoviesService
}

// NewMoviesHandler returns MoviesHandler.
func NewMoviesHandler(svc *moviesservice.MoviesService) *MoviesHandler {
	return &MoviesHandler{svc: svc}
}

// List handles GET /api/v1/movies.
//
// @Summary      List movies
// @Tags         movies
// @Produce      json
// @Param        limit   query  int  false  "Limit"   default(20)
// @Param        offset  query  int  false  "Offset"  default(0)
// @Success      200  {object}  dto.MovieListResponse
// @Router       /movies [get]
func (h *MoviesHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	resp, err := h.svc.List(r.Context(), limit, offset)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

// GetByID handles GET /api/v1/movies/{id}.
//
// @Summary      Get movie by ID
// @Tags         movies
// @Produce      json
// @Param        id   path  int  true  "Movie ID"
// @Success      200  {object}  dto.MovieResponse
// @Failure      404  {object}  httputil.ErrorResponse
// @Router       /movies/{id} [get]
func (h *MoviesHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	resp, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "movie not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

// Create handles POST /api/v1/movies.
//
// @Summary      Create movie
// @Tags         movies
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body  dto.CreateMovieRequest  true  "Movie"
// @Success      201   {object}  dto.MovieResponse
// @Failure      400   {object}  httputil.ErrorResponse
// @Failure      401   {object}  httputil.ErrorResponse
// @Router       /movies [post]
func (h *MoviesHandler) Create(w http.ResponseWriter, r *http.Request) {
	adminID, ok := appmiddleware.AdminIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req dto.CreateMovieRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid json")
		return
	}
	resp, err := h.svc.Create(r.Context(), adminID, req)
	if err != nil {
		if errors.Is(err, authservice.ErrInvalidInput) {
			httputil.WriteError(w, http.StatusBadRequest, "invalid input")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, resp)
}

// Update handles PUT /api/v1/movies/{id}.
//
// @Summary      Update movie
// @Tags         movies
// @Security     BearerAuth
// @Param        id    path  int  true  "Movie ID"
// @Param        body  body  dto.UpdateMovieRequest  true  "Movie"
// @Success      200   {object}  dto.MovieResponse
// @Router       /movies/{id} [put]
func (h *MoviesHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req dto.UpdateMovieRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid json")
		return
	}
	resp, err := h.svc.Update(r.Context(), id, req)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "movie not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}