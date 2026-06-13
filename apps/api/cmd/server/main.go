package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/travelista/api/internal/config"
	"github.com/travelista/api/internal/database"
	"github.com/travelista/api/internal/handlers"
	"github.com/travelista/api/internal/middleware"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.New(&cfg.Database)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Set Gin mode
	if cfg.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize Gin router
	router := gin.Default()

	// Apply middleware
	router.Use(middleware.CORSMiddleware(cfg))

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"version": cfg.Server.APIVersion,
		})
	})

	// API v1 routes
	v1 := router.Group("/api/" + cfg.Server.APIVersion)
	{
		// Initialize handlers
		authHandler := handlers.NewAuthHandler(db.DB, cfg)

		// Public routes
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Protected routes
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(cfg))
		{
			protected.GET("/auth/me", authHandler.GetMe)
		}
	}

	// Start server
	log.Printf("Server starting on port %s in %s mode", cfg.Server.Port, cfg.Server.Env)
	if err := router.Run(":" + cfg.Server.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

// Made with Bob
