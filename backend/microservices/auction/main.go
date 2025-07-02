package main

import (
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"backend/microservices/auction/api/controllers"
	"backend/microservices/auction/api/services"
	"backend/shared/clients"
)

func main() {
	// Load environment variables
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found")
	}

	// Initialize MongoDB client
	mongoURI := os.Getenv("MONGODB_URI")
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017"
	}
	
	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "hausr"
	}
	
	mongoClient, err := clients.NewMongoClient(mongoURI, dbName)
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}
	defer mongoClient.Close()

	// Initialize RabbitMQ client
	rabbitMQURL := os.Getenv("RABBITMQ_URL")
	if rabbitMQURL == "" {
		rabbitMQURL = "amqp://guest:guest@localhost:5672/"
	}
	
	rabbitMQClient, err := clients.NewRabbitMQClient(rabbitMQURL)
	if err != nil {
		log.Fatal("Failed to connect to RabbitMQ:", err)
	}
	defer rabbitMQClient.Close()

	// Initialize service
	auctionService := services.NewAuctionService(mongoClient)

	// Initialize controller
	auctionController := controllers.NewAuctionController(auctionService, rabbitMQClient)

	// Initialize Gin router
	router := gin.Default()

	// Configure CORS
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Authorization"}
	router.Use(cors.New(config))

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "auction"})
	})

	// API routes
	api := router.Group("/api/v1")
	{
		// Auction routes
		api.POST("/auctions", auctionController.CreateAuction)
		api.GET("/auctions/:id", auctionController.GetAuction)
		api.PUT("/auctions/:id", auctionController.UpdateAuction)
		api.POST("/auctions/:id/end", auctionController.EndAuction)
		api.GET("/auctions", auctionController.GetAuctions)
		api.GET("/auctions/active", auctionController.GetActiveAuctions)
		
		// Bid routes
		api.POST("/auctions/:id/bids", auctionController.PlaceBid)
		api.GET("/auctions/:id/bids", auctionController.GetAuctionBids)
	}

	// Get port from environment variable
	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}

	log.Printf("Auction service starting on port %s", port)
	log.Fatal(router.Run(":" + port))
}
