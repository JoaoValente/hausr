package controllers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"backend/microservices/auction/api/models"
	"backend/microservices/auction/api/services"
	"backend/shared/clients"
)

type AuctionController struct {
	auctionService *services.AuctionService
	rabbitMQ       *clients.RabbitMQClient
}

func NewAuctionController(auctionService *services.AuctionService, rabbitMQ *clients.RabbitMQClient) *AuctionController {
	return &AuctionController{
		auctionService: auctionService,
		rabbitMQ:       rabbitMQ,
	}
}

func (ac *AuctionController) CreateAuction(c *gin.Context) {
	var req models.CreateAuctionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	auction, err := ac.auctionService.CreateAuction(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Publish auction created event
	event := map[string]interface{}{
		"type": "auction.created",
		"data": auction,
	}
	eventData, _ := json.Marshal(event)
	if err := ac.rabbitMQ.PublishMessage("auction.events", eventData); err != nil {
		log.Printf("Failed to publish auction created event: %v", err)
	}

	c.JSON(http.StatusCreated, auction)
}

func (ac *AuctionController) GetAuction(c *gin.Context) {
	auctionID := c.Param("id")
	
	auction, err := ac.auctionService.GetAuctionByID(auctionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Auction not found"})
		return
	}

	c.JSON(http.StatusOK, auction)
}

func (ac *AuctionController) GetAuctions(c *gin.Context) {
	auctions, err := ac.auctionService.GetAllAuctions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"auctions": auctions})
}

func (ac *AuctionController) GetActiveAuctions(c *gin.Context) {
	auctions, err := ac.auctionService.GetActiveAuctions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"auctions": auctions})
}

func (ac *AuctionController) UpdateAuction(c *gin.Context) {
	auctionID := c.Param("id")
	
	var req models.UpdateAuctionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	auction, err := ac.auctionService.UpdateAuction(auctionID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Publish auction updated event
	event := map[string]interface{}{
		"type": "auction.updated",
		"data": auction,
	}
	eventData, _ := json.Marshal(event)
	if err := ac.rabbitMQ.PublishMessage("auction.events", eventData); err != nil {
		log.Printf("Failed to publish auction updated event: %v", err)
	}

	c.JSON(http.StatusOK, auction)
}

func (ac *AuctionController) EndAuction(c *gin.Context) {
	auctionID := c.Param("id")
	
	auction, err := ac.auctionService.EndAuction(auctionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Publish auction ended event
	event := map[string]interface{}{
		"type": "auction.ended",
		"data": auction,
	}
	eventData, _ := json.Marshal(event)
	if err := ac.rabbitMQ.PublishMessage("auction.events", eventData); err != nil {
		log.Printf("Failed to publish auction ended event: %v", err)
	}

	c.JSON(http.StatusOK, auction)
}

func (ac *AuctionController) PlaceBid(c *gin.Context) {
	auctionID := c.Param("id")
	
	var req models.PlaceBidRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	bid, err := ac.auctionService.PlaceBid(auctionID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Publish bid placed event
	event := map[string]interface{}{
		"type": "bid.placed",
		"data": bid,
	}
	eventData, _ := json.Marshal(event)
	if err := ac.rabbitMQ.PublishMessage("auction.events", eventData); err != nil {
		log.Printf("Failed to publish bid placed event: %v", err)
	}

	c.JSON(http.StatusCreated, bid)
}

func (ac *AuctionController) GetAuctionBids(c *gin.Context) {
	auctionID := c.Param("id")
	
	bids, err := ac.auctionService.GetAuctionBids(auctionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"bids": bids})
}
