package controllers

import (
	"backend/shared/clients"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type GatewayController struct {
	rabbitMQ *clients.RabbitMQClient
}

func NewGatewayController(rabbitMQ *clients.RabbitMQClient) *GatewayController {
	return &GatewayController{
		rabbitMQ: rabbitMQ,
	}
}

// Property routes
func (gc *GatewayController) GetProperties(c *gin.Context) {
	// Forward request to property service
	message := map[string]interface{}{
		"action":    "get_properties",
		"requestId": uuid.New().String(),
		"query":     c.Request.URL.Query(),
	}

	msgBytes, _ := json.Marshal(message)
	err := gc.rabbitMQ.PublishMessage("property_queue", msgBytes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Request forwarded to property service"})
}

func (gc *GatewayController) CreateProperty(c *gin.Context) {
	var propertyData map[string]interface{}
	if err := c.ShouldBindJSON(&propertyData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message := map[string]interface{}{
		"action":    "create_property",
		"requestId": uuid.New().String(),
		"data":      propertyData,
	}

	msgBytes, _ := json.Marshal(message)
	err := gc.rabbitMQ.PublishMessage("property_queue", msgBytes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Property creation request forwarded"})
}

func (gc *GatewayController) UpdateProperty(c *gin.Context) {
	propertyID := c.Param("id")
	var propertyData map[string]interface{}
	if err := c.ShouldBindJSON(&propertyData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message := map[string]interface{}{
		"action":     "update_property",
		"requestId":  uuid.New().String(),
		"propertyId": propertyID,
		"data":       propertyData,
	}

	msgBytes, _ := json.Marshal(message)
	err := gc.rabbitMQ.PublishMessage("property_queue", msgBytes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Property update request forwarded"})
}

func (gc *GatewayController) DeleteProperty(c *gin.Context) {
	propertyID := c.Param("id")

	message := map[string]interface{}{
		"action":     "delete_property",
		"requestId":  uuid.New().String(),
		"propertyId": propertyID,
	}

	msgBytes, _ := json.Marshal(message)
	err := gc.rabbitMQ.PublishMessage("property_queue", msgBytes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Property deletion request forwarded"})
}

// User routes
func (gc *GatewayController) RegisterUser(c *gin.Context) {
	var userData map[string]interface{}
	if err := c.ShouldBindJSON(&userData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message := map[string]interface{}{
		"action":    "register_user",
		"requestId": uuid.New().String(),
		"data":      userData,
	}

	msgBytes, _ := json.Marshal(message)
	err := gc.rabbitMQ.PublishMessage("user_queue", msgBytes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User registration request forwarded"})
}

func (gc *GatewayController) LoginUser(c *gin.Context) {
	var loginData map[string]interface{}
	if err := c.ShouldBindJSON(&loginData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message := map[string]interface{}{
		"action":    "login_user",
		"requestId": uuid.New().String(),
		"data":      loginData,
	}

	msgBytes, _ := json.Marshal(message)
	err := gc.rabbitMQ.PublishMessage("user_queue", msgBytes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Login request forwarded"})
}

// Transaction routes
func (gc *GatewayController) CreateTransaction(c *gin.Context) {
	var transactionData map[string]interface{}
	if err := c.ShouldBindJSON(&transactionData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message := map[string]interface{}{
		"action":    "create_transaction",
		"requestId": uuid.New().String(),
		"data":      transactionData,
	}

	msgBytes, _ := json.Marshal(message)
	err := gc.rabbitMQ.PublishMessage("transaction_queue", msgBytes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Transaction request forwarded"})
}

func (gc *GatewayController) GetTransactions(c *gin.Context) {
	message := map[string]interface{}{
		"action":    "get_transactions",
		"requestId": uuid.New().String(),
		"query":     c.Request.URL.Query(),
	}

	msgBytes, _ := json.Marshal(message)
	err := gc.rabbitMQ.PublishMessage("transaction_queue", msgBytes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Transaction query forwarded"})
}

// Auction routes
func (gc *GatewayController) CreateAuction(c *gin.Context) {
	var auctionData map[string]interface{}
	if err := c.ShouldBindJSON(&auctionData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message := map[string]interface{}{
		"action":    "create_auction",
		"requestId": uuid.New().String(),
		"data":      auctionData,
	}

	msgBytes, _ := json.Marshal(message)
	err := gc.rabbitMQ.PublishMessage("auction_queue", msgBytes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Auction creation request forwarded"})
}

func (gc *GatewayController) GetAuctions(c *gin.Context) {
	message := map[string]interface{}{
		"action":    "get_auctions",
		"requestId": uuid.New().String(),
		"query":     c.Request.URL.Query(),
	}

	msgBytes, _ := json.Marshal(message)
	err := gc.rabbitMQ.PublishMessage("auction_queue", msgBytes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Auction query forwarded"})
}

func (gc *GatewayController) PlaceBid(c *gin.Context) {
	var bidData map[string]interface{}
	if err := c.ShouldBindJSON(&bidData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message := map[string]interface{}{
		"action":    "place_bid",
		"requestId": uuid.New().String(),
		"data":      bidData,
	}

	msgBytes, _ := json.Marshal(message)
	err := gc.rabbitMQ.PublishMessage("auction_queue", msgBytes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Bid placement request forwarded"})
}
