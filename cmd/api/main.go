package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/william-franco/movie-rentals-go-api/internal/config"
	"github.com/william-franco/movie-rentals-go-api/internal/handler"
	appmiddleware "github.com/william-franco/movie-rentals-go-api/internal/middleware"
	"github.com/william-franco/movie-rentals-go-api/internal/store"
)

// @title           Movie Rentals Go API
// @version         1.0
// @description     Movie catalog and rentals with due dates, return flow, and per-day overdue fines.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    https://github.com/william-franco/movie-rentals-go-api

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8092
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dbPath := config.DBPath()
	st, err := store.Open(dbPath)
	if err != nil {
		slog.Error("database", slog.Any("err", err))
		os.Exit(1)
	}
	defer st.Close()

	addr := fmt.Sprintf(":%s", port)
	logger := appmiddleware.NewLogger()
	logger.Info("server start", slog.String("addr", addr), slog.String("db", dbPath))
	if err := http.ListenAndServe(addr, handler.NewRouter(st)); err != nil {
		logger.Error("server stopped", slog.Any("err", err))
		os.Exit(1)
	}
}