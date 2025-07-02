package models

import (
	"backend/shared/models"
	"time"
)

type TransactionRequest struct {
	PropertyID      string                  `json:"propertyId" binding:"required"`
	BuyerID         string                  `json:"buyerId" binding:"required"`
	SellerID        string                  `json:"sellerId" binding:"required"`
	TransactionType models.TransactionType  `json:"transactionType" binding:"required"`
	Amount          float64                 `json:"amount" binding:"required,gt=0"`
	StartDate       time.Time               `json:"startDate" binding:"required"`
	EndDate         *time.Time              `json:"endDate"`
}

type TransactionResponse struct {
	*models.Transaction
	Property *models.Property `json:"property,omitempty"`
	Buyer    *models.User     `json:"buyer,omitempty"`
	Seller   *models.User     `json:"seller,omitempty"`
}

type TransactionListResponse struct {
	Transactions []models.Transaction `json:"transactions"`
	Total        int64                `json:"total"`
	Page         int                  `json:"page"`
	Limit        int                  `json:"limit"`
}
