package main

import (
	"log"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	config := LoadConfig()

	if config.GoogleMapsAPIKey == "" {
		log.Fatal("GOOGLE_MAPS_API_KEY environment variable is required")
	}

	// Initialize traffic service
	trafficService, err := NewTrafficService(config.GoogleMapsAPIKey)
	if err != nil {
		log.Fatalf("Failed to initialize traffic service: %v", err)
	}

	// Initialize handlers
	handlers := NewHandlers(trafficService)

	// Create a new Gin router
	r := gin.Default()

	// Enable CORS for frontend access
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
		})
	})

	// API routes
	api := r.Group("/api/v1")
	{
		// Get all crossings
		api.GET("/crossings", handlers.GetAllCrossings)

		// Causeway routes
		api.GET("/crossings/causeway", handlers.GetCauseway)
		api.GET("/crossings/causeway/both", handlers.GetCausewayBothDirections)

		// Tuas Second Link routes
		api.GET("/crossings/tuas", handlers.GetTuasSecondLink)
		api.GET("/crossings/tuas/both", handlers.GetTuasBothDirections)
	}

	// Start the server
	port := ":" + config.Port
	log.Printf("Starting server on port %s", port)
	r.Run(port)
}
