package main

import (
	"backend/microservices/gateway/api/controllers"
	"backend/shared/clients"
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Initialize RabbitMQ client
	rabbitMQURL := getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")
	rabbitMQ, err := clients.NewRabbitMQClient(rabbitMQURL)
	if err != nil {
		log.Fatal("Failed to connect to RabbitMQ:", err)
	}
	defer rabbitMQ.Close()

	// Initialize Gin router
	router := gin.Default()

	// Configure CORS
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"*"}
	router.Use(cors.New(config))

	// Initialize controllers
	gatewayController := controllers.NewGatewayController(rabbitMQ)

	// API routes
	api := router.Group("/api/v1")
	{
		// Property routes
		properties := api.Group("/properties")
		{
			properties.GET("", gatewayController.GetProperties)
			properties.POST("", gatewayController.CreateProperty)
			properties.PUT("/:id", gatewayController.UpdateProperty)
			properties.DELETE("/:id", gatewayController.DeleteProperty)
		}

		// User routes
		users := api.Group("/users")
		{
			users.POST("/register", gatewayController.RegisterUser)
			users.POST("/login", gatewayController.LoginUser)
		}

		// Transaction routes
		transactions := api.Group("/transactions")
		{
			transactions.GET("", gatewayController.GetTransactions)
			transactions.POST("", gatewayController.CreateTransaction)
		}

		// Auction routes
		auctions := api.Group("/auctions")
		{
			auctions.GET("", gatewayController.GetAuctions)
			auctions.POST("", gatewayController.CreateAuction)
			auctions.POST("/bid", gatewayController.PlaceBid)
		}
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	port := getEnv("PORT", "8080")
	log.Printf("Gateway service starting on port %s", port)
	router.Run(":" + port)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
