package main

import (
	"backend/microservices/property/api/controllers"
	"backend/microservices/property/api/services"
	"backend/shared/clients"
	"encoding/json"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

type MessageHandler struct {
	propertyService *services.PropertyService
}

func NewMessageHandler(propertyService *services.PropertyService) *MessageHandler {
	return &MessageHandler{
		propertyService: propertyService,
	}
}

func (mh *MessageHandler) handleMessage(body []byte) {
	var message map[string]interface{}
	if err := json.Unmarshal(body, &message); err != nil {
		log.Printf("Error unmarshalling message: %v", err)
		return
	}

	action, ok := message["action"].(string)
	if !ok {
		log.Printf("Invalid action in message")
		return
	}

	switch action {
	case "get_properties":
		// Handle get properties request
		log.Printf("Handling get_properties request")
	case "create_property":
		// Handle create property request
		log.Printf("Handling create_property request")
	case "update_property":
		// Handle update property request
		log.Printf("Handling update_property request")
	case "delete_property":
		// Handle delete property request
		log.Printf("Handling delete_property request")
	default:
		log.Printf("Unknown action: %s", action)
	}
}

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Initialize MongoDB client
	mongoURI := getEnv("MONGODB_URI", "mongodb://localhost:27017")
	dbName := getEnv("DB_NAME", "hausr")
	mongoClient, err := clients.NewMongoClient(mongoURI, dbName)
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}
	defer mongoClient.Close()

	// Initialize RabbitMQ client
	rabbitMQURL := getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")
	rabbitMQ, err := clients.NewRabbitMQClient(rabbitMQURL)
	if err != nil {
		log.Fatal("Failed to connect to RabbitMQ:", err)
	}
	defer rabbitMQ.Close()

	// Initialize services
	propertyService := services.NewPropertyService(mongoClient)
	messageHandler := NewMessageHandler(propertyService)

	// Start consuming messages from RabbitMQ
	go func() {
		msgs, err := rabbitMQ.ConsumeMessages("property_queue")
		if err != nil {
			log.Fatal("Failed to consume messages:", err)
		}

		log.Println("Property service listening for messages...")
		for msg := range msgs {
			messageHandler.handleMessage(msg.Body)
		}
	}()

	// Initialize HTTP server for direct API calls (optional)
	router := gin.Default()
	propertyController := controllers.NewPropertyController(propertyService)

	api := router.Group("/api/v1")
	{
		properties := api.Group("/properties")
		{
			properties.GET("", propertyController.GetProperties)
			properties.POST("", propertyController.CreateProperty)
			properties.GET("/:id", propertyController.GetProperty)
			properties.PUT("/:id", propertyController.UpdateProperty)
			properties.DELETE("/:id", propertyController.DeleteProperty)
			properties.GET("/location", propertyController.GetPropertiesByLocation)
		}
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "property"})
	})

	port := getEnv("PORT", "8081")
	log.Printf("Property service starting on port %s", port)
	router.Run(":" + port)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
