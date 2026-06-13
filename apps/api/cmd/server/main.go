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
		destinationHandler := handlers.NewDestinationHandler(db.DB, cfg)
		packageHandler := handlers.NewPackageHandler(db.DB, cfg)
		bookingHandler := handlers.NewBookingHandler(db.DB, cfg)
		paymentHandler := handlers.NewPaymentHandler(db.DB, cfg)

		// Public routes
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Public destination routes
		destinations := v1.Group("/destinations")
		{
			destinations.GET("", destinationHandler.GetDestinations)
			destinations.GET("/:id", destinationHandler.GetDestination)
		}

		// Public package routes
		packages := v1.Group("/packages")
		{
			packages.GET("", packageHandler.GetPackages)
			packages.GET("/:id", packageHandler.GetPackage)
		}

		// Protected routes
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(cfg))
		{
			// Auth routes
			protected.GET("/auth/me", authHandler.GetMe)

			// Destination management (Admin/Agent only)
			protected.POST("/destinations", destinationHandler.CreateDestination)
			protected.PUT("/destinations/:id", destinationHandler.UpdateDestination)
			protected.DELETE("/destinations/:id", destinationHandler.DeleteDestination)

			// Package management (Agent only)
			protected.POST("/packages", packageHandler.CreatePackage)
			protected.PUT("/packages/:id", packageHandler.UpdatePackage)
			protected.DELETE("/packages/:id", packageHandler.DeletePackage)
			protected.POST("/packages/:id/itinerary", packageHandler.AddItinerary)

			// Booking routes
			protected.POST("/bookings", bookingHandler.CreateBooking)
			protected.GET("/bookings", bookingHandler.GetBookings)
			protected.GET("/bookings/:id", bookingHandler.GetBooking)
			protected.PUT("/bookings/:id/status", bookingHandler.UpdateBookingStatus)
			protected.POST("/bookings/:id/cancel", bookingHandler.CancelBooking)

			// Payment routes
			protected.POST("/payments/initiate", paymentHandler.InitiatePayment)
			protected.POST("/payments/verify", paymentHandler.VerifyPayment)
			protected.GET("/payments/history", paymentHandler.GetPaymentHistory)
			protected.POST("/payments/refund", paymentHandler.InitiateRefund)
		}
	}

	// Start server
	log.Printf("Server starting on port %s in %s mode", cfg.Server.Port, cfg.Server.Env)
	if err := router.Run(":" + cfg.Server.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

// Made with Bob
