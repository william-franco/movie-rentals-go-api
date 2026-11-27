package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/william-franco/movie-rentals-go-api/internal/config"
	appmiddleware "github.com/william-franco/movie-rentals-go-api/internal/middleware"
	"github.com/william-franco/movie-rentals-go-api/internal/service"
	"github.com/william-franco/movie-rentals-go-api/internal/store"

	_ "github.com/william-franco/movie-rentals-go-api/docs"
)

// NewRouter builds the HTTP router.
func NewRouter(st *store.Store) http.Handler {
	authSvc := service.NewAuthService(st)
	moviesSvc := service.NewMoviesService(st)
	rentalsSvc := service.NewRentalsService(st, st)
	healthH := &HealthHandler{}
	authH := NewAuthHandler(authSvc)
	moviesH := NewMoviesHandler(moviesSvc)
	rentalsH := NewRentalsHandler(rentalsSvc)

	r := chi.NewRouter()
	log := appmiddleware.NewLogger()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(appmiddleware.CORS())
	r.Use(appmiddleware.AccessLog(log))
	r.Use(middleware.Recoverer)

	r.Get("/health", healthH.Get)
	if config.IsDevelopment() {
		r.Get("/swagger/*", httpSwagger.WrapHandler)
	}

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/register", authH.Register)
		r.Post("/auth/login", authH.Login)

		r.Get("/movies", moviesH.List)
		r.Get("/movies/{id}", moviesH.GetByID)

		r.Get("/rentals", rentalsH.List)
		r.Get("/rentals/{id}", rentalsH.GetByID)

		r.Group(func(r chi.Router) {
			r.Use(appmiddleware.RequireJWT())
			r.Post("/movies", moviesH.Create)
			r.Post("/rentals", rentalsH.Create)
			r.Post("/rentals/{id}/return", rentalsH.Return)
		})
	})

	return r
}