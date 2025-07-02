package main

import (
	"log"
	"net/http"
	"os"
	"hausr/microservices/map/handlers"

	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"
)

func main() {
	// Set up Gin router
	router := gin.Default()

	// CORS middleware
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:4200", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: true,
	}))

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "hausr-map-service",
		})
	})

	// API routes
	v1 := router.Group("/api/v1")
	{
		// Map tiles and data endpoints
		v1.GET("/map/tiles/:z/:x/:y", handlers.MapTileHandler)
		v1.GET("/map/search", handlers.SearchHandler)
		v1.GET("/map/geocode", handlers.GeocodeHandler)
		v1.GET("/map/reverse-geocode", handlers.ReverseGeocodeHandler)
		v1.GET("/map/boundaries/:type", handlers.BoundariesHandler)
		v1.GET("/map/properties/nearby", handlers.NearbyPropertiesHandler)
		v1.GET("/map/properties/bounds", handlers.PropertiesInBoundsHandler)
		v1.GET("/map/districts", handlers.DistrictsHandler)
		v1.GET("/map/neighborhoods", handlers.NeighborhoodsHandler)
	}

	// Get port from environment or default to 8084
	port := os.Getenv("PORT")
	if port == "" {
		port = "8084"
	}

	log.Printf("Map service starting on port %s", port)
	log.Fatal(router.Run(":" + port))
}
