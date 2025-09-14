package main

import (
	"log"
	"net/http"

	"github.com/DewaSRY/chi-backend/internal/config"
	"github.com/DewaSRY/chi-backend/internal/handler"
	"github.com/DewaSRY/chi-backend/internal/repository/postgres"
	"github.com/DewaSRY/chi-backend/internal/service"
	"github.com/DewaSRY/chi-backend/pkg/database"
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
)

var port = ":8080"

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.NewPostgresConnection(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()
	// Initialize repositories
	userRepo := postgres.NewUserRepository(db)

	// Initialize services
	userService := service.NewUserService(userRepo)

	// Initialize handlers
	userHandler := handler.NewUserHandler(userService)

	// Setup router
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)

	r.Route("/api/v1", func(r chi.Router) {
		userHandler.RegisterRoutes(r)
	})

	log.Printf("server_running_on %s", port)
	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatalf("error_running_server: %v", err)
	}
}
