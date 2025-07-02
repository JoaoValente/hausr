package models

import (
	"backend/shared/models"
)

type PropertyRequest struct {
	Title        string                  `json:"title"`
	Description  string                  `json:"description"`
	PropertyType models.PropertyType     `json:"propertyType"`
	Price        float64                 `json:"price"`
	Location     models.Location         `json:"location"`
	Bedrooms     int                     `json:"bedrooms"`
	Bathrooms    int                     `json:"bathrooms"`
	SquareFeet   int                     `json:"squareFeet"`
	Images       []string                `json:"images"`
	Features     []string                `json:"features"`
	OwnerID      string                  `json:"ownerId"`
}

type PropertyResponse struct {
	*models.Property
}

type PropertyListResponse struct {
	Properties []models.Property `json:"properties"`
	Total      int64             `json:"total"`
	Page       int               `json:"page"`
	Limit      int               `json:"limit"`
}
