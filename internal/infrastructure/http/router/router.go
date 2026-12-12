package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/william-franco/movie-rentals-go-api/internal/infrastructure/config"
	"github.com/william-franco/movie-rentals-go-api/internal/infrastructure/http/handler"
	appmiddleware "github.com/william-franco/movie-rentals-go-api/internal/infrastructure/http/middleware"

	_ "github.com/william-franco/movie-rentals-go-api/docs"
)

// Handlers groups HTTP handlers for routing.
type Handlers struct {
	Health     *handler.HealthHandler
	AdminAuth  *handler.AdminAuthHandler
	ClientAuth *handler.ClientAuthHandler
	Address    *handler.AddressHandler
	Movies     *handler.MoviesHandler
	Rentals    *handler.RentalsHandler
	Clients    *handler.ClientsHandler
}

// New builds the HTTP router from pre-wired handlers.
func New(h Handlers) http.Handler {
	r := chi.NewRouter()
	log := appmiddleware.NewLogger()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(appmiddleware.CORS())
	r.Use(appmiddleware.AccessLog(log))
	r.Use(middleware.Recoverer)

	r.Get("/health", h.Health.Get)
	if config.IsDevelopment() {
		r.Get("/swagger/*", httpSwagger.WrapHandler)
	}

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/admin/login", h.AdminAuth.Login)
		r.Post("/auth/client/register", h.ClientAuth.Register)
		r.Post("/auth/client/login", h.ClientAuth.Login)
		r.Get("/address/cep/{cep}", h.Address.GetByCEP)

		r.Get("/movies", h.Movies.List)
		r.Get("/movies/{id}", h.Movies.GetByID)
		r.Get("/rentals", h.Rentals.List)
		r.Get("/rentals/{id}", h.Rentals.GetByID)

		r.Group(func(r chi.Router) {
			r.Use(appmiddleware.RequireAdmin())
			r.Post("/movies", h.Movies.Create)
			r.Put("/movies/{id}", h.Movies.Update)
		})

		r.Group(func(r chi.Router) {
			r.Use(appmiddleware.RequireClient())
			r.Post("/rentals", h.Rentals.Create)
			r.Post("/rentals/{id}/return", h.Rentals.Return)
			r.Get("/clients/me", h.Clients.Me)
			r.Get("/clients/me/rentals", h.Clients.MyRentals)
		})
	})

	return r
}