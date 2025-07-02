package services

import (
	"backend/microservices/property/api/models"
	"backend/shared/clients"
	sharedModels "backend/shared/models"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type PropertyService struct {
	mongoClient *clients.MongoClient
}

func NewPropertyService(mongoClient *clients.MongoClient) *PropertyService {
	return &PropertyService{
		mongoClient: mongoClient,
	}
}

func (ps *PropertyService) CreateProperty(req *models.PropertyRequest) (*sharedModels.Property, error) {
	ownerID, err := primitive.ObjectIDFromHex(req.OwnerID)
	if err != nil {
		return nil, err
	}

	property := &sharedModels.Property{
		ID:          primitive.NewObjectID(),
		Title:       req.Title,
		Description: req.Description,
		Type:        req.PropertyType,
		Price:       req.Price,
		Location:    req.Location,
		Features: sharedModels.PropertyFeatures{
			Bedrooms:   req.Bedrooms,
			Bathrooms:  float32(req.Bathrooms),
			SquareFeet: req.SquareFeet,
			Amenities:  req.Features,
		},
		Images:    req.Images,
		Status:    sharedModels.PropertyStatusAvailable,
		OwnerID:   ownerID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	collection := ps.mongoClient.GetCollection("properties")
	_, err = collection.InsertOne(context.Background(), property)
	if err != nil {
		return nil, err
	}

	return property, nil
}

func (ps *PropertyService) GetProperties(page, limit int, filters map[string]interface{}) (*models.PropertyListResponse, error) {
	collection := ps.mongoClient.GetCollection("properties")
	
	// Build filter
	filter := bson.M{}
	if propertyType, ok := filters["propertyType"]; ok {
		filter["propertyType"] = propertyType
	}
	if minPrice, ok := filters["minPrice"]; ok {
		if filter["price"] == nil {
			filter["price"] = bson.M{}
		}
		filter["price"].(bson.M)["$gte"] = minPrice
	}
	if maxPrice, ok := filters["maxPrice"]; ok {
		if filter["price"] == nil {
			filter["price"] = bson.M{}
		}
		filter["price"].(bson.M)["$lte"] = maxPrice
	}
	if city, ok := filters["city"]; ok {
		filter["address.city"] = city
	}
	if state, ok := filters["state"]; ok {
		filter["address.state"] = state
	}

	// Count total documents
	total, err := collection.CountDocuments(context.Background(), filter)
	if err != nil {
		return nil, err
	}

	// Calculate skip
	skip := (page - 1) * limit

	// Find documents
	findOptions := options.Find()
	findOptions.SetLimit(int64(limit))
	findOptions.SetSkip(int64(skip))
	findOptions.SetSort(bson.D{{Key: "createdAt", Value: -1}})

	cursor, err := collection.Find(context.Background(), filter, findOptions)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var properties []sharedModels.Property
	if err = cursor.All(context.Background(), &properties); err != nil {
		return nil, err
	}

	return &models.PropertyListResponse{
		Properties: properties,
		Total:      total,
		Page:       page,
		Limit:      limit,
	}, nil
}

func (ps *PropertyService) GetPropertyByID(id string) (*sharedModels.Property, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	collection := ps.mongoClient.GetCollection("properties")
	var property sharedModels.Property
	err = collection.FindOne(context.Background(), bson.M{"_id": objectID}).Decode(&property)
	if err != nil {
		return nil, err
	}

	return &property, nil
}

func (ps *PropertyService) UpdateProperty(id string, updates map[string]interface{}) (*sharedModels.Property, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	updates["updatedAt"] = time.Now()
	
	collection := ps.mongoClient.GetCollection("properties")
	_, err = collection.UpdateOne(
		context.Background(),
		bson.M{"_id": objectID},
		bson.M{"$set": updates},
	)
	if err != nil {
		return nil, err
	}

	return ps.GetPropertyByID(id)
}

func (ps *PropertyService) DeleteProperty(id string) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	collection := ps.mongoClient.GetCollection("properties")
	_, err = collection.DeleteOne(context.Background(), bson.M{"_id": objectID})
	return err
}

func (ps *PropertyService) GetPropertiesByLocation(lat, lng, radius float64) ([]sharedModels.Property, error) {
	collection := ps.mongoClient.GetCollection("properties")
	
	// MongoDB geospatial query for nearby properties
	filter := bson.M{
		"coordinates": bson.M{
			"$nearSphere": bson.M{
				"$geometry": bson.M{
					"type":        "Point",
					"coordinates": []float64{lng, lat},
				},
				"$maxDistance": radius * 1000, // Convert km to meters
			},
		},
	}

	cursor, err := collection.Find(context.Background(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var properties []sharedModels.Property
	if err = cursor.All(context.Background(), &properties); err != nil {
		return nil, err
	}

	return properties, nil
}
