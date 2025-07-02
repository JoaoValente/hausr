package models

import (
	"time"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type AuctionStatus string
type AuctionType string

const (
	AuctionStatusScheduled AuctionStatus = "scheduled"
	AuctionStatusActive    AuctionStatus = "active"
	AuctionStatusClosed    AuctionStatus = "closed"
	AuctionStatusCanceled  AuctionStatus = "canceled"
)

const (
	AuctionTypeEnglish AuctionType = "english"    // Ascending bid auction
	AuctionTypeDutch   AuctionType = "dutch"      // Descending price auction
	AuctionTypeSealed  AuctionType = "sealed_bid" // Sealed bid auction
)

type Bid struct {
	ID        primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	BidderID  primitive.ObjectID `json:"bidderId" bson:"bidderId"`
	Amount    float64            `json:"amount" bson:"amount"`
	PlacedAt  time.Time          `json:"placedAt" bson:"placedAt"`
	IsWinning bool               `json:"isWinning" bson:"isWinning"`
	IsValid   bool               `json:"isValid" bson:"isValid"`
}

type AuctionSettings struct {
	BidIncrement     float64       `json:"bidIncrement" bson:"bidIncrement"`
	AutoExtend       bool          `json:"autoExtend" bson:"autoExtend"`
	ExtensionTime    time.Duration `json:"extensionTime" bson:"extensionTime"`
	MaxBidIncrement  float64       `json:"maxBidIncrement,omitempty" bson:"maxBidIncrement,omitempty"`
	BuyNowPrice      float64       `json:"buyNowPrice,omitempty" bson:"buyNowPrice,omitempty"`
	RequireDeposit   bool          `json:"requireDeposit" bson:"requireDeposit"`
	DepositAmount    float64       `json:"depositAmount,omitempty" bson:"depositAmount,omitempty"`
}

type Auction struct {
	ID           primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	PropertyID   primitive.ObjectID `json:"propertyId" bson:"propertyId"`
	SellerID     primitive.ObjectID `json:"sellerId" bson:"sellerId"`
	Title        string             `json:"title" bson:"title"`
	Description  string             `json:"description" bson:"description"`
	Type         AuctionType        `json:"type" bson:"type"`
	Status       AuctionStatus      `json:"status" bson:"status"`
	StartPrice   float64            `json:"startPrice" bson:"startPrice"`
	ReservePrice float64            `json:"reservePrice" bson:"reservePrice"`
	CurrentBid   float64            `json:"currentBid" bson:"currentBid"`
	WinningBid   *Bid               `json:"winningBid,omitempty" bson:"winningBid,omitempty"`
	Bids         []Bid              `json:"bids" bson:"bids"`
	Settings     AuctionSettings    `json:"settings" bson:"settings"`
	StartTime    time.Time          `json:"startTime" bson:"startTime"`
	EndTime      time.Time          `json:"endTime" bson:"endTime"`
	CreatedAt    time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt    time.Time          `json:"updatedAt" bson:"updatedAt"`
	ViewCount    int                `json:"viewCount" bson:"viewCount"`
	BidCount     int                `json:"bidCount" bson:"bidCount"`
	WatchCount   int                `json:"watchCount" bson:"watchCount"`
	IsFeatured   bool               `json:"isFeatured" bson:"isFeatured"`
}

type AuctionCreateRequest struct {
	PropertyID   primitive.ObjectID `json:"propertyId" binding:"required"`
	Title        string             `json:"title" binding:"required"`
	Description  string             `json:"description"`
	Type         AuctionType        `json:"type" binding:"required"`
	StartPrice   float64            `json:"startPrice" binding:"required,gt=0"`
	ReservePrice float64            `json:"reservePrice" binding:"required,gte=0"`
	Settings     AuctionSettings    `json:"settings"`
	StartTime    time.Time          `json:"startTime" binding:"required"`
	EndTime      time.Time          `json:"endTime" binding:"required"`
}

type AuctionUpdateRequest struct {
	Title       *string          `json:"title,omitempty"`
	Description *string          `json:"description,omitempty"`
	Settings    *AuctionSettings `json:"settings,omitempty"`
	StartTime   *time.Time       `json:"startTime,omitempty"`
	EndTime     *time.Time       `json:"endTime,omitempty"`
}

type BidRequest struct {
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

type AuctionFilter struct {
	Status       *AuctionStatus `json:"status,omitempty"`
	Type         *AuctionType   `json:"type,omitempty"`
	MinPrice     *float64       `json:"minPrice,omitempty"`
	MaxPrice     *float64       `json:"maxPrice,omitempty"`
	SellerID     *string        `json:"sellerId,omitempty"`
	PropertyType *string       `json:"propertyType,omitempty"`
	City         *string        `json:"city,omitempty"`
	State        *string        `json:"state,omitempty"`
	StartAfter   *time.Time     `json:"startAfter,omitempty"`
	EndBefore    *time.Time     `json:"endBefore,omitempty"`
}

type AuctionSearchRequest struct {
	Query    string        `json:"query,omitempty"`
	Filter   AuctionFilter `json:"filter,omitempty"`
	Page     int           `json:"page"`
	Limit    int           `json:"limit"`
	SortBy   string        `json:"sortBy,omitempty"`
	SortDesc bool          `json:"sortDesc,omitempty"`
}

type AuctionSearchResponse struct {
	Auctions   []Auction `json:"auctions"`
	Total      int64     `json:"total"`
	Page       int       `json:"page"`
	Limit      int       `json:"limit"`
	TotalPages int       `json:"totalPages"`
}

type AuctionStatsResponse struct {
	TotalAuctions  int64   `json:"totalAuctions"`
	ActiveAuctions int64   `json:"activeAuctions"`
	EndingSoon     int64   `json:"endingSoon"`    // Ending within 24 hours
	AvgCurrentBid  float64 `json:"avgCurrentBid"`
	HighestBid     float64 `json:"highestBid"`
}

type BidHistory struct {
	BidderID  primitive.ObjectID `json:"bidderId"`
	Amount    float64            `json:"amount"`
	PlacedAt  time.Time          `json:"placedAt"`
	IsWinning bool               `json:"isWinning"`
}

type UserBidHistory struct {
	AuctionID    primitive.ObjectID `json:"auctionId"`
	PropertyID   primitive.ObjectID `json:"propertyId"`
	AuctionTitle string             `json:"auctionTitle"`
	BidAmount    float64            `json:"bidAmount"`
	PlacedAt     time.Time          `json:"placedAt"`
	IsWinning    bool               `json:"isWinning"`
	Status       AuctionStatus      `json:"status"`
}
