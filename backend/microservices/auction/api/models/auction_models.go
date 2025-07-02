package models

import (
	"backend/shared/models"
	"time"
)

type AuctionRequest struct {
	PropertyID    string    `json:"propertyId" binding:"required"`
	StartingPrice float64   `json:"startingPrice" binding:"required,gt=0"`
	StartTime     time.Time `json:"startTime" binding:"required"`
	EndTime       time.Time `json:"endTime" binding:"required"`
	BidIncrement  float64   `json:"bidIncrement" binding:"required,gt=0"`
}

type BidRequest struct {
	AuctionID string  `json:"auctionId" binding:"required"`
	BidderID  string  `json:"bidderId" binding:"required"`
	Amount    float64 `json:"amount" binding:"required,gt=0"`
}

type AuctionResponse struct {
	*models.Auction
	Property *models.Property `json:"property,omitempty"`
	Bids     []models.Bid     `json:"bids,omitempty"`
}

type AuctionListResponse struct {
	Auctions []models.Auction `json:"auctions"`
	Total    int64            `json:"total"`
	Page     int              `json:"page"`
	Limit    int              `json:"limit"`
}
