package main

import (
	"log"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"api/internal/config"
	"api/internal/handler"
	"api/internal/service"

	_ "api/docs" // Import generated docs
)

// @title           Border Crossing Traffic API
// @version         1.0
// @description     API for checking traffic conditions at Singapore-Malaysia border crossings
// @description     Provides real-time traffic information for Johor-Singapore Causeway and Tuas Second Link

// @contact.name   API Support
// @contact.email  support@example.com

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /api/v1

// @schemes   http https
func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize traffic service
	trafficService, err := service.NewTrafficService(cfg.GoogleMapsAPIKey)
	if err != nil {
		log.Fatalf("Failed to initialize traffic service: %v", err)
	}

	// Initialize handlers
	crossingHandler := handler.NewCrossingHandler(trafficService)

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

	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API routes
	api := r.Group("/api/v1")
	{
		// Get all crossings
		api.GET("/crossings", crossingHandler.GetAllCrossings)

		// Causeway routes
		api.GET("/crossings/causeway", crossingHandler.GetCauseway)
		api.GET("/crossings/causeway/both", crossingHandler.GetCausewayBothDirections)

		// Tuas Second Link routes
		api.GET("/crossings/tuas", crossingHandler.GetTuasSecondLink)
		api.GET("/crossings/tuas/both", crossingHandler.GetTuasBothDirections)
	}

	// Start the server
	port := ":" + cfg.Port
	log.Printf("Starting server on port %s", port)
	if err := r.Run(port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
