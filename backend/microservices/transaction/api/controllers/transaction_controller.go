package controllers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"backend/microservices/transaction/api/models"
	"backend/microservices/transaction/api/services"
	"backend/shared/clients"
)

type TransactionController struct {
	transactionService *services.TransactionService
	rabbitMQ           *clients.RabbitMQClient
}

func NewTransactionController(transactionService *services.TransactionService, rabbitMQ *clients.RabbitMQClient) *TransactionController {
	return &TransactionController{
		transactionService: transactionService,
		rabbitMQ:           rabbitMQ,
	}
}

func (tc *TransactionController) CreateTransaction(c *gin.Context) {
	var req models.CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	transaction, err := tc.transactionService.CreateTransaction(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Publish transaction created event
	event := map[string]interface{}{
		"type": "transaction.created",
		"data": transaction,
	}
	eventData, _ := json.Marshal(event)
	if err := tc.rabbitMQ.PublishMessage("transaction.events", eventData); err != nil {
		log.Printf("Failed to publish transaction created event: %v", err)
	}

	c.JSON(http.StatusCreated, transaction)
}

func (tc *TransactionController) GetTransaction(c *gin.Context) {
	transactionID := c.Param("id")
	
	transaction, err := tc.transactionService.GetTransactionByID(transactionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Transaction not found"})
		return
	}

	c.JSON(http.StatusOK, transaction)
}

func (tc *TransactionController) GetTransactions(c *gin.Context) {
	transactions, err := tc.transactionService.GetAllTransactions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"transactions": transactions})
}

func (tc *TransactionController) GetTransactionsByUser(c *gin.Context) {
	userID := c.Param("user_id")
	
	transactions, err := tc.transactionService.GetTransactionsByUserID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"transactions": transactions})
}

func (tc *TransactionController) GetTransactionsByProperty(c *gin.Context) {
	propertyID := c.Param("property_id")
	
	transactions, err := tc.transactionService.GetTransactionsByPropertyID(propertyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"transactions": transactions})
}

func (tc *TransactionController) UpdateTransactionStatus(c *gin.Context) {
	transactionID := c.Param("id")
	
	var req models.UpdateTransactionStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	transaction, err := tc.transactionService.UpdateTransactionStatus(transactionID, req.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Publish transaction status updated event
	event := map[string]interface{}{
		"type": "transaction.status_updated",
		"data": transaction,
	}
	eventData, _ := json.Marshal(event)
	if err := tc.rabbitMQ.PublishMessage("transaction.events", eventData); err != nil {
		log.Printf("Failed to publish transaction status updated event: %v", err)
	}

	c.JSON(http.StatusOK, transaction)
}

func (tc *TransactionController) ProcessPayment(c *gin.Context) {
	transactionID := c.Param("id")
	
	var req models.ProcessPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	transaction, err := tc.transactionService.ProcessPayment(transactionID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Publish payment processed event
	event := map[string]interface{}{
		"type": "payment.processed",
		"data": transaction,
	}
	eventData, _ := json.Marshal(event)
	if err := tc.rabbitMQ.PublishMessage("transaction.events", eventData); err != nil {
		log.Printf("Failed to publish payment processed event: %v", err)
	}

	c.JSON(http.StatusOK, transaction)
}
