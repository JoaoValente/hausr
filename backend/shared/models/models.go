package models

import (
	"time"
)

// Common API response types
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"totalPages"`
}

// Event types for RabbitMQ
type EventType string

const (
	EventPropertyCreated   EventType = "property.created"
	EventPropertyUpdated   EventType = "property.updated"
	EventPropertyDeleted   EventType = "property.deleted"
	EventUserRegistered    EventType = "user.registered"
	EventUserUpdated       EventType = "user.updated"
	EventAuctionCreated    EventType = "auction.created"
	EventAuctionStarted    EventType = "auction.started"
	EventAuctionEnded      EventType = "auction.ended"
	EventBidPlaced         EventType = "bid.placed"
	EventTransactionCreated EventType = "transaction.created"
	EventTransactionCompleted EventType = "transaction.completed"
	EventPaymentProcessed  EventType = "payment.processed"
)

type Event struct {
	ID        string                 `json:"id"`
	Type      EventType              `json:"type"`
	Data      map[string]interface{} `json:"data"`
	Timestamp time.Time              `json:"timestamp"`
	Source    string                 `json:"source"`
}
