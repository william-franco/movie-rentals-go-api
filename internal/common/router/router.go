package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/william-franco/movie-rentals-go-api/internal/common/config"
	"github.com/william-franco/movie-rentals-go-api/internal/common/database"
	appmiddleware "github.com/william-franco/movie-rentals-go-api/internal/common/middleware"
	addresshandler "github.com/william-franco/movie-rentals-go-api/internal/features/address/handler"
	authhandler "github.com/william-franco/movie-rentals-go-api/internal/features/auth/handler"
	authrepo "github.com/william-franco/movie-rentals-go-api/internal/features/auth/repository"
	authservice "github.com/william-franco/movie-rentals-go-api/internal/features/auth/service"
	clientshandler "github.com/william-franco/movie-rentals-go-api/internal/features/clients/handler"
	clientsservice "github.com/william-franco/movie-rentals-go-api/internal/features/clients/service"
	healthhandler "github.com/william-franco/movie-rentals-go-api/internal/features/health/handler"
	movieshandler "github.com/william-franco/movie-rentals-go-api/internal/features/movies/handler"
	moviesrepo "github.com/william-franco/movie-rentals-go-api/internal/features/movies/repository"
	moviesservice "github.com/william-franco/movie-rentals-go-api/internal/features/movies/service"
	rentalshandler "github.com/william-franco/movie-rentals-go-api/internal/features/rentals/handler"
	rentalsrepo "github.com/william-franco/movie-rentals-go-api/internal/features/rentals/repository"
	rentalsservice "github.com/william-franco/movie-rentals-go-api/internal/features/rentals/service"

	_ "github.com/william-franco/movie-rentals-go-api/docs"
)

// New builds the HTTP router.
func New(db *database.DB) http.Handler {
	authRepository := authrepo.New(db)
	moviesRepository := moviesrepo.New(db)
	rentalsRepository := rentalsrepo.New(db)

	adminAuth := authservice.NewAdminAuthService(authRepository)
	clientAuth := authservice.NewClientAuthService(authRepository, nil)
	moviesSvc := moviesservice.NewMoviesService(moviesRepository)
	rentalsSvc := rentalsservice.NewRentalsService(rentalsRepository, moviesRepository)
	clientsSvc := clientsservice.NewClientsService(authRepository)

	healthH := &healthhandler.HealthHandler{}
	adminAuthH := authhandler.NewAdminAuthHandler(adminAuth)
	clientAuthH := authhandler.NewClientAuthHandler(clientAuth)
	addressH := addresshandler.NewAddressHandler()
	moviesH := movieshandler.NewMoviesHandler(moviesSvc)
	rentalsH := rentalshandler.NewRentalsHandler(rentalsSvc)
	clientsH := clientshandler.NewClientsHandler(clientsSvc, rentalsSvc)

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
		r.Post("/auth/admin/login", adminAuthH.Login)
		r.Post("/auth/client/register", clientAuthH.Register)
		r.Post("/auth/client/login", clientAuthH.Login)
		r.Get("/address/cep/{cep}", addressH.GetByCEP)

		r.Get("/movies", moviesH.List)
		r.Get("/movies/{id}", moviesH.GetByID)
		r.Get("/rentals", rentalsH.List)
		r.Get("/rentals/{id}", rentalsH.GetByID)

		r.Group(func(r chi.Router) {
			r.Use(appmiddleware.RequireAdmin())
			r.Post("/movies", moviesH.Create)
			r.Put("/movies/{id}", moviesH.Update)
		})

		r.Group(func(r chi.Router) {
			r.Use(appmiddleware.RequireClient())
			r.Post("/rentals", rentalsH.Create)
			r.Post("/rentals/{id}/return", rentalsH.Return)
			r.Get("/clients/me", clientsH.Me)
			r.Get("/clients/me/rentals", clientsH.MyRentals)
		})
	})

	return r
}