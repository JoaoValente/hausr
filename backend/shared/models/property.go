package models

import (
	"time"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type PropertyType string
type PropertyStatus string
type TransactionType string

const (
	PropertyTypeHouse     PropertyType = "house"
	PropertyTypeApartment PropertyType = "apartment"
	PropertyTypeCondo     PropertyType = "condo"
	PropertyTypeTownhouse PropertyType = "townhouse"
	PropertyTypeLand      PropertyType = "land"
)

const (
	PropertyStatusAvailable PropertyStatus = "available"
	PropertyStatusSold      PropertyStatus = "sold"
	PropertyStatusRented    PropertyStatus = "rented"
	PropertyStatusPending   PropertyStatus = "pending"
)

const (
	TransactionTypeSale   TransactionType = "sale"
	TransactionTypeRental TransactionType = "rental"
	TransactionTypeAuction TransactionType = "auction"
)

type Location struct {
	Latitude  float64 `json:"latitude" bson:"latitude"`
	Longitude float64 `json:"longitude" bson:"longitude"`
	Address   string  `json:"address" bson:"address"`
	City      string  `json:"city" bson:"city"`
	State     string  `json:"state" bson:"state"`
	ZipCode   string  `json:"zipCode" bson:"zipCode"`
	Country   string  `json:"country" bson:"country"`
}

type PropertyFeatures struct {
	Bedrooms      int      `json:"bedrooms" bson:"bedrooms"`
	Bathrooms     float32  `json:"bathrooms" bson:"bathrooms"`
	SquareFeet    int      `json:"squareFeet" bson:"squareFeet"`
	LotSize       float64  `json:"lotSize" bson:"lotSize"`
	YearBuilt     int      `json:"yearBuilt" bson:"yearBuilt"`
	Parking       int      `json:"parking" bson:"parking"`
	Amenities     []string `json:"amenities" bson:"amenities"`
	HasGarage     bool     `json:"hasGarage" bson:"hasGarage"`
	HasPool       bool     `json:"hasPool" bson:"hasPool"`
	HasGarden     bool     `json:"hasGarden" bson:"hasGarden"`
	PetFriendly   bool     `json:"petFriendly" bson:"petFriendly"`
	Furnished     bool     `json:"furnished" bson:"furnished"`
}

type Property struct {
	ID              primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Title           string             `json:"title" bson:"title"`
	Description     string             `json:"description" bson:"description"`
	Type            PropertyType       `json:"type" bson:"type"`
	Status          PropertyStatus     `json:"status" bson:"status"`
	TransactionType TransactionType    `json:"transactionType" bson:"transactionType"`
	Price           float64            `json:"price" bson:"price"`
	RentPrice       float64            `json:"rentPrice,omitempty" bson:"rentPrice,omitempty"`
	Location        Location           `json:"location" bson:"location"`
	Features        PropertyFeatures   `json:"features" bson:"features"`
	Images          []string           `json:"images" bson:"images"`
	OwnerID         primitive.ObjectID `json:"ownerId" bson:"ownerId"`
	AgentID         primitive.ObjectID `json:"agentId,omitempty" bson:"agentId,omitempty"`
	CreatedAt       time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt       time.Time          `json:"updatedAt" bson:"updatedAt"`
	ViewCount       int                `json:"viewCount" bson:"viewCount"`
	IsFeatured      bool               `json:"isFeatured" bson:"isFeatured"`
}

type PropertyFilter struct {
	MinPrice        *float64         `json:"minPrice,omitempty"`
	MaxPrice        *float64         `json:"maxPrice,omitempty"`
	PropertyType    *PropertyType    `json:"propertyType,omitempty"`
	TransactionType *TransactionType `json:"transactionType,omitempty"`
	MinBedrooms     *int             `json:"minBedrooms,omitempty"`
	MaxBedrooms     *int             `json:"maxBedrooms,omitempty"`
	MinBathrooms    *float32         `json:"minBathrooms,omitempty"`
	MaxBathrooms    *float32         `json:"maxBathrooms,omitempty"`
	MinSquareFeet   *int             `json:"minSquareFeet,omitempty"`
	MaxSquareFeet   *int             `json:"maxSquareFeet,omitempty"`
	City            *string          `json:"city,omitempty"`
	State           *string          `json:"state,omitempty"`
	ZipCode         *string          `json:"zipCode,omitempty"`
	HasGarage       *bool            `json:"hasGarage,omitempty"`
	HasPool         *bool            `json:"hasPool,omitempty"`
	HasGarden       *bool            `json:"hasGarden,omitempty"`
	PetFriendly     *bool            `json:"petFriendly,omitempty"`
	Furnished       *bool            `json:"furnished,omitempty"`
}

type PropertySearchRequest struct {
	Query    string          `json:"query,omitempty"`
	Filter   PropertyFilter  `json:"filter,omitempty"`
	Page     int             `json:"page"`
	Limit    int             `json:"limit"`
	SortBy   string          `json:"sortBy,omitempty"`
	SortDesc bool            `json:"sortDesc,omitempty"`
}

type PropertySearchResponse struct {
	Properties []Property `json:"properties"`
	Total      int64      `json:"total"`
	Page       int        `json:"page"`
	Limit      int        `json:"limit"`
	TotalPages int        `json:"totalPages"`
}
