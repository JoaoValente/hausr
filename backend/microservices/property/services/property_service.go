package services

import (
	"context"
	"fmt"
	"time"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"backend/shared/models"
	"backend/shared/clients"
)

type PropertyService struct {
	db        *clients.MongoDB
	publisher *clients.RabbitMQClient
}

func NewPropertyService(db *clients.MongoDB, publisher *clients.RabbitMQClient) *PropertyService {
	return &PropertyService{
		db:        db,
		publisher: publisher,
	}
}

func (ps *PropertyService) CreateProperty(ctx context.Context, property *models.Property) (*models.Property, error) {
	property.ID = primitive.NewObjectID()
	property.CreatedAt = time.Now()
	property.UpdatedAt = time.Now()
	property.ViewCount = 0
	property.Status = models.PropertyStatusAvailable

	collection := ps.db.GetCollection(clients.PropertiesCollection)
	_, err := collection.InsertOne(ctx, property)
	if err != nil {
		return nil, fmt.Errorf("failed to create property: %w", err)
	}

	// Publish event
	if ps.publisher != nil {
		eventData := map[string]interface{}{
			"propertyId": property.ID.Hex(),
			"ownerId":    property.OwnerID.Hex(),
			"type":       property.Type,
			"price":      property.Price,
		}
		ps.publisher.PublishEvent(string(models.EventPropertyCreated), eventData, "property-service")
	}

	return property, nil
}

func (ps *PropertyService) GetProperty(ctx context.Context, id string) (*models.Property, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid property ID: %w", err)
	}

	collection := ps.db.GetCollection(clients.PropertiesCollection)
	var property models.Property
	err = collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&property)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("property not found")
		}
		return nil, fmt.Errorf("failed to get property: %w", err)
	}

	// Increment view count
	go ps.incrementViewCount(id)

	return &property, nil
}

func (ps *PropertyService) UpdateProperty(ctx context.Context, id string, updateData map[string]interface{}) (*models.Property, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid property ID: %w", err)
	}

	updateData["updatedAt"] = time.Now()

	collection := ps.db.GetCollection(clients.PropertiesCollection)
	filter := bson.M{"_id": objectID}
	update := bson.M{"$set": updateData}

	var property models.Property
	err = collection.FindOneAndUpdate(ctx, filter, update, options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&property)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("property not found")
		}
		return nil, fmt.Errorf("failed to update property: %w", err)
	}

	// Publish event
	if ps.publisher != nil {
		eventData := map[string]interface{}{
			"propertyId": property.ID.Hex(),
			"changes":    updateData,
		}
		ps.publisher.PublishEvent(string(models.EventPropertyUpdated), eventData, "property-service")
	}

	return &property, nil
}

func (ps *PropertyService) DeleteProperty(ctx context.Context, id string) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid property ID: %w", err)
	}

	collection := ps.db.GetCollection(clients.PropertiesCollection)
	result, err := collection.DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		return fmt.Errorf("failed to delete property: %w", err)
	}

	if result.DeletedCount == 0 {
		return fmt.Errorf("property not found")
	}

	// Publish event
	if ps.publisher != nil {
		eventData := map[string]interface{}{
			"propertyId": id,
		}
		ps.publisher.PublishEvent(string(models.EventPropertyDeleted), eventData, "property-service")
	}

	return nil
}

func (ps *PropertyService) SearchProperties(ctx context.Context, req *models.PropertySearchRequest) (*models.PropertySearchResponse, error) {
	collection := ps.db.GetCollection(clients.PropertiesCollection)

	// Build filter
	filter := bson.M{}
	
	// Text search
	if req.Query != "" {
		filter["$text"] = bson.M{"$search": req.Query}
	}

	// Apply filters
	if req.Filter.MinPrice != nil {
		filter["price"] = bson.M{"$gte": *req.Filter.MinPrice}
	}
	if req.Filter.MaxPrice != nil {
		if filter["price"] == nil {
			filter["price"] = bson.M{}
		}
		filter["price"].(bson.M)["$lte"] = *req.Filter.MaxPrice
	}

	if req.Filter.PropertyType != nil {
		filter["type"] = *req.Filter.PropertyType
	}

	if req.Filter.TransactionType != nil {
		filter["transactionType"] = *req.Filter.TransactionType
	}

	if req.Filter.MinBedrooms != nil {
		filter["features.bedrooms"] = bson.M{"$gte": *req.Filter.MinBedrooms}
	}
	if req.Filter.MaxBedrooms != nil {
		if filter["features.bedrooms"] == nil {
			filter["features.bedrooms"] = bson.M{}
		}
		filter["features.bedrooms"].(bson.M)["$lte"] = *req.Filter.MaxBedrooms
	}

	if req.Filter.City != nil {
		filter["location.city"] = bson.M{"$regex": *req.Filter.City, "$options": "i"}
	}

	if req.Filter.State != nil {
		filter["location.state"] = bson.M{"$regex": *req.Filter.State, "$options": "i"}
	}

	if req.Filter.HasGarage != nil {
		filter["features.hasGarage"] = *req.Filter.HasGarage
	}

	// Count total documents
	total, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to count properties: %w", err)
	}

	// Set up pagination
	page := req.Page
	if page < 1 {
		page = 1
	}
	limit := req.Limit
	if limit < 1 {
		limit = 20
	}
	skip := (page - 1) * limit

	// Set up sorting
	sortField := "createdAt"
	sortOrder := -1 // descending by default
	if req.SortBy != "" {
		sortField = req.SortBy
	}
	if !req.SortDesc {
		sortOrder = 1
	}

	findOptions := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(limit)).
		SetSort(bson.D{{Key: sortField, Value: sortOrder}})

	cursor, err := collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to search properties: %w", err)
	}
	defer cursor.Close(ctx)

	var properties []models.Property
	if err = cursor.All(ctx, &properties); err != nil {
		return nil, fmt.Errorf("failed to decode properties: %w", err)
	}

	totalPages := int((total + int64(limit) - 1) / int64(limit))

	return &models.PropertySearchResponse{
		Properties: properties,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (ps *PropertyService) GetPropertiesByOwner(ctx context.Context, ownerID string, page, limit int) ([]models.Property, error) {
	objectID, err := primitive.ObjectIDFromHex(ownerID)
	if err != nil {
		return nil, fmt.Errorf("invalid owner ID: %w", err)
	}

	collection := ps.db.GetCollection(clients.PropertiesCollection)
	filter := bson.M{"ownerId": objectID}

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	skip := (page - 1) * limit

	findOptions := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(limit)).
		SetSort(bson.D{{Key: "createdAt", Value: -1}})

	cursor, err := collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to get properties by owner: %w", err)
	}
	defer cursor.Close(ctx)

	var properties []models.Property
	if err = cursor.All(ctx, &properties); err != nil {
		return nil, fmt.Errorf("failed to decode properties: %w", err)
	}

	return properties, nil
}

func (ps *PropertyService) GetFeaturedProperties(ctx context.Context, limit int) ([]models.Property, error) {
	collection := ps.db.GetCollection(clients.PropertiesCollection)
	filter := bson.M{"isFeatured": true, "status": models.PropertyStatusAvailable}

	if limit < 1 {
		limit = 10
	}

	findOptions := options.Find().
		SetLimit(int64(limit)).
		SetSort(bson.D{{Key: "viewCount", Value: -1}})

	cursor, err := collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to get featured properties: %w", err)
	}
	defer cursor.Close(ctx)

	var properties []models.Property
	if err = cursor.All(ctx, &properties); err != nil {
		return nil, fmt.Errorf("failed to decode properties: %w", err)
	}

	return properties, nil
}

func (ps *PropertyService) incrementViewCount(propertyID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(propertyID)
	if err != nil {
		return
	}

	collection := ps.db.GetCollection(clients.PropertiesCollection)
	filter := bson.M{"_id": objectID}
	update := bson.M{"$inc": bson.M{"viewCount": 1}}

	collection.UpdateOne(ctx, filter, update)
}
