package models

import (
	"time"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TransactionStatus string
type PaymentMethod string
type PaymentStatus string

const (
	TransactionStatusPending   TransactionStatus = "pending"
	TransactionStatusConfirmed TransactionStatus = "confirmed"
	TransactionStatusCompleted TransactionStatus = "completed"
	TransactionStatusCanceled  TransactionStatus = "canceled"
	TransactionStatusFailed    TransactionStatus = "failed"
)

const (
	PaymentMethodCreditCard PaymentMethod = "credit_card"
	PaymentMethodDebitCard  PaymentMethod = "debit_card"
	PaymentMethodBankTransfer PaymentMethod = "bank_transfer"
	PaymentMethodCrypto     PaymentMethod = "crypto"
	PaymentMethodCash       PaymentMethod = "cash"
	PaymentMethodCheck      PaymentMethod = "check"
)

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusProcessing PaymentStatus = "processing"
	PaymentStatusCompleted PaymentStatus = "completed"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusRefunded  PaymentStatus = "refunded"
)

type PaymentDetails struct {
	Method          PaymentMethod `json:"method" bson:"method"`
	Status          PaymentStatus `json:"status" bson:"status"`
	Amount          float64       `json:"amount" bson:"amount"`
	Currency        string        `json:"currency" bson:"currency"`
	ProcessorTxnID  string        `json:"processorTxnId,omitempty" bson:"processorTxnId,omitempty"`
	ProcessorName   string        `json:"processorName,omitempty" bson:"processorName,omitempty"`
	ProcessedAt     time.Time     `json:"processedAt,omitempty" bson:"processedAt,omitempty"`
	FailureReason   string        `json:"failureReason,omitempty" bson:"failureReason,omitempty"`
}

type Commission struct {
	AgentID    primitive.ObjectID `json:"agentId,omitempty" bson:"agentId,omitempty"`
	Rate       float64            `json:"rate" bson:"rate"`           // Percentage
	Amount     float64            `json:"amount" bson:"amount"`       // Calculated amount
	IsPaid     bool               `json:"isPaid" bson:"isPaid"`
	PaidAt     time.Time          `json:"paidAt,omitempty" bson:"paidAt,omitempty"`
}

type EscrowDetails struct {
	EscrowID       string    `json:"escrowId" bson:"escrowId"`
	Provider       string    `json:"provider" bson:"provider"`
	Amount         float64   `json:"amount" bson:"amount"`
	IsReleased     bool      `json:"isReleased" bson:"isReleased"`
	ReleasedAt     time.Time `json:"releasedAt,omitempty" bson:"releasedAt,omitempty"`
	ReleasedToID   primitive.ObjectID `json:"releasedToId,omitempty" bson:"releasedToId,omitempty"`
}

type Transaction struct {
	ID                primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	PropertyID        primitive.ObjectID `json:"propertyId" bson:"propertyId"`
	BuyerID           primitive.ObjectID `json:"buyerId" bson:"buyerId"`
	SellerID          primitive.ObjectID `json:"sellerId" bson:"sellerId"`
	AuctionID         primitive.ObjectID `json:"auctionId,omitempty" bson:"auctionId,omitempty"`
	Type              TransactionType    `json:"type" bson:"type"`
	Status            TransactionStatus  `json:"status" bson:"status"`
	Amount            float64            `json:"amount" bson:"amount"`
	Currency          string             `json:"currency" bson:"currency"`
	PaymentDetails    PaymentDetails     `json:"paymentDetails" bson:"paymentDetails"`
	Commission        Commission         `json:"commission,omitempty" bson:"commission,omitempty"`
	EscrowDetails     *EscrowDetails     `json:"escrowDetails,omitempty" bson:"escrowDetails,omitempty"`
	ContractTerms     string             `json:"contractTerms,omitempty" bson:"contractTerms,omitempty"`
	Notes             string             `json:"notes,omitempty" bson:"notes,omitempty"`
	ScheduledDate     time.Time          `json:"scheduledDate,omitempty" bson:"scheduledDate,omitempty"`
	CompletedAt       time.Time          `json:"completedAt,omitempty" bson:"completedAt,omitempty"`
	CreatedAt         time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt         time.Time          `json:"updatedAt" bson:"updatedAt"`
}

type TransactionCreateRequest struct {
	PropertyID     primitive.ObjectID `json:"propertyId" binding:"required"`
	BuyerID        primitive.ObjectID `json:"buyerId" binding:"required"`
	AuctionID      primitive.ObjectID `json:"auctionId,omitempty"`
	Type           TransactionType    `json:"type" binding:"required"`
	Amount         float64            `json:"amount" binding:"required,gt=0"`
	Currency       string             `json:"currency" binding:"required"`
	PaymentMethod  PaymentMethod      `json:"paymentMethod" binding:"required"`
	ContractTerms  string             `json:"contractTerms,omitempty"`
	Notes          string             `json:"notes,omitempty"`
	ScheduledDate  time.Time          `json:"scheduledDate,omitempty"`
	UseEscrow      bool               `json:"useEscrow"`
	EscrowProvider string             `json:"escrowProvider,omitempty"`
}

type TransactionUpdateRequest struct {
	Status        *TransactionStatus `json:"status,omitempty"`
	PaymentMethod *PaymentMethod     `json:"paymentMethod,omitempty"`
	ContractTerms *string            `json:"contractTerms,omitempty"`
	Notes         *string            `json:"notes,omitempty"`
	ScheduledDate *time.Time         `json:"scheduledDate,omitempty"`
}

type PaymentRequest struct {
	TransactionID   primitive.ObjectID `json:"transactionId" binding:"required"`
	PaymentMethod   PaymentMethod      `json:"paymentMethod" binding:"required"`
	PaymentDetails  map[string]interface{} `json:"paymentDetails"` // Card details, bank info, etc.
}

type TransactionFilter struct {
	Status     *TransactionStatus `json:"status,omitempty"`
	Type       *TransactionType   `json:"type,omitempty"`
	BuyerID    *string            `json:"buyerId,omitempty"`
	SellerID   *string            `json:"sellerId,omitempty"`
	PropertyID *string            `json:"propertyId,omitempty"`
	AuctionID  *string            `json:"auctionId,omitempty"`
	MinAmount  *float64           `json:"minAmount,omitempty"`
	MaxAmount  *float64           `json:"maxAmount,omitempty"`
	Currency   *string            `json:"currency,omitempty"`
	DateFrom   *time.Time         `json:"dateFrom,omitempty"`
	DateTo     *time.Time         `json:"dateTo,omitempty"`
}

type TransactionSearchRequest struct {
	Filter   TransactionFilter `json:"filter,omitempty"`
	Page     int               `json:"page"`
	Limit    int               `json:"limit"`
	SortBy   string            `json:"sortBy,omitempty"`
	SortDesc bool              `json:"sortDesc,omitempty"`
}

type TransactionSearchResponse struct {
	Transactions []Transaction `json:"transactions"`
	Total        int64         `json:"total"`
	Page         int           `json:"page"`
	Limit        int           `json:"limit"`
	TotalPages   int           `json:"totalPages"`
}

type TransactionStatsResponse struct {
	TotalTransactions     int64   `json:"totalTransactions"`
	CompletedTransactions int64   `json:"completedTransactions"`
	PendingTransactions   int64   `json:"pendingTransactions"`
	TotalVolume           float64 `json:"totalVolume"`
	AvgTransactionAmount  float64 `json:"avgTransactionAmount"`
	CommissionEarned      float64 `json:"commissionEarned"`
}

type EscrowReleaseRequest struct {
	TransactionID primitive.ObjectID `json:"transactionId" binding:"required"`
	ReleaseToID   primitive.ObjectID `json:"releaseToId" binding:"required"`
	Reason        string             `json:"reason,omitempty"`
}
