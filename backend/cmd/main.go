package main

import (
	"fmt"
	"log"
	"net/http"

	_ "github.com/DewaSRY/chi-backend/docs"

	"github.com/DewaSRY/chi-backend/internal/config"
	"github.com/DewaSRY/chi-backend/internal/handler"
	"github.com/DewaSRY/chi-backend/internal/repository/postgres"
	"github.com/DewaSRY/chi-backend/internal/service"
	"github.com/DewaSRY/chi-backend/pkg/database"
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"

	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Chi backend Example
// @version 1.0
// @description Example API with Scalar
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

	r.Use(middleware.AllowContentType("application/json"))

	// API routes
	r.Route("/api/v1", func(r chi.Router) {
		userHandler.RegisterRoutes(r)
	})

	// Serve swagger.json so Scalar can read it
	r.Mount("/swagger", httpSwagger.WrapHandler)

	// Docs route (dynamic Swagger URL based on request)
	r.Get("/docs", handler.SwaggerHandler)

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("server_running_on http://%s%s", cfg.Host, addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("error_running_server: %v", err)
	}
}
