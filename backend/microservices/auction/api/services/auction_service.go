package services

import (
	"backend/microservices/auction/api/models"
	"backend/shared/clients"
	sharedModels "backend/shared/models"
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type AuctionService struct {
	mongoClient *clients.MongoClient
}

func NewAuctionService(mongoClient *clients.MongoClient) *AuctionService {
	return &AuctionService{
		mongoClient: mongoClient,
	}
}

func (as *AuctionService) CreateAuction(req *models.AuctionRequest) (*sharedModels.Auction, error) {
	propertyID, err := primitive.ObjectIDFromHex(req.PropertyID)
	if err != nil {
		return nil, err
	}

	// Validate that end time is after start time
	if req.EndTime.Before(req.StartTime) {
		return nil, errors.New("end time must be after start time")
	}

	auction := &sharedModels.Auction{
		ID:         primitive.NewObjectID(),
		PropertyID: propertyID,
		Type:       sharedModels.AuctionTypeEnglish,
		Status:     sharedModels.AuctionStatusActive,
		StartPrice: req.StartingPrice,
		CurrentBid: req.StartingPrice,
		Settings: sharedModels.AuctionSettings{
			BidIncrement: req.BidIncrement,
		},
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	collection := as.mongoClient.GetCollection("auctions")
	_, err = collection.InsertOne(context.Background(), auction)
	if err != nil {
		return nil, err
	}

	return auction, nil
}

func (as *AuctionService) GetAuctions(page, limit int, filters map[string]interface{}) (*models.AuctionListResponse, error) {
	collection := as.mongoClient.GetCollection("auctions")
	
	// Build filter
	filter := bson.M{}
	if status, ok := filters["status"]; ok {
		filter["status"] = status
	}
	if propertyID, ok := filters["propertyId"]; ok {
		if objID, err := primitive.ObjectIDFromHex(propertyID.(string)); err == nil {
			filter["propertyId"] = objID
		}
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
	findOptions.SetSort(bson.D{primitive.E{Key: "createdAt", Value: -1}})

	cursor, err := collection.Find(context.Background(), filter, findOptions)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var auctions []sharedModels.Auction
	if err = cursor.All(context.Background(), &auctions); err != nil {
		return nil, err
	}

	return &models.AuctionListResponse{
		Auctions: auctions,
		Total:    total,
		Page:     page,
		Limit:    limit,
	}, nil
}

func (as *AuctionService) GetAuctionByID(id string) (*sharedModels.Auction, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	collection := as.mongoClient.GetCollection("auctions")
	var auction sharedModels.Auction
	err = collection.FindOne(context.Background(), bson.M{"_id": objectID}).Decode(&auction)
	if err != nil {
		return nil, err
	}

	return &auction, nil
}

func (as *AuctionService) PlaceBid(req *models.BidRequest) (*sharedModels.Bid, error) {
	auctionID, err := primitive.ObjectIDFromHex(req.AuctionID)
	if err != nil {
		return nil, err
	}

	bidderID, err := primitive.ObjectIDFromHex(req.BidderID)
	if err != nil {
		return nil, err
	}

	// Get auction
	auction, err := as.GetAuctionByID(req.AuctionID)
	if err != nil {
		return nil, err
	}

	// Validate auction is active
	now := time.Now()
	if auction.Status != "active" || now.Before(auction.StartTime) || now.After(auction.EndTime) {
		return nil, errors.New("auction is not active")
	}

	// Validate bid amount
	minBid := auction.CurrentBid + auction.Settings.BidIncrement
	if req.Amount < minBid {
		return nil, errors.New("bid amount too low")
	}

	// Create bid
	bid := &sharedModels.Bid{
		ID:        primitive.NewObjectID(),
		BidderID:  bidderID,
		Amount:    req.Amount,
		PlacedAt:  time.Now(),
		IsWinning: false,
		IsValid:   true,
	}

	// Start transaction
	collection := as.mongoClient.GetCollection("bids")
	_, err = collection.InsertOne(context.Background(), bid)
	if err != nil {
		return nil, err
	}

	// Update auction with new highest bid
	auctionCollection := as.mongoClient.GetCollection("auctions")
	_, err = auctionCollection.UpdateOne(
		context.Background(),
		bson.M{"_id": auctionID},
		bson.M{
			"$set": bson.M{
				"currentBid":       req.Amount,
				"highestBidderId": bidderID,
				"updatedAt":       time.Now(),
			},
		},
	)
	if err != nil {
		return nil, err
	}

	return bid, nil
}

func (as *AuctionService) GetBidsByAuction(auctionID string) ([]sharedModels.Bid, error) {
	objectID, err := primitive.ObjectIDFromHex(auctionID)
	if err != nil {
		return nil, err
	}

	collection := as.mongoClient.GetCollection("bids")
	findOptions := options.Find()
	findOptions.SetSort(bson.D{primitive.E{Key: "placedAt", Value: -1}})

	cursor, err := collection.Find(context.Background(), bson.M{"auctionId": objectID}, findOptions)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var bids []sharedModels.Bid
	if err = cursor.All(context.Background(), &bids); err != nil {
		return nil, err
	}

	return bids, nil
}

func (as *AuctionService) EndAuction(auctionID string) error {
	objectID, err := primitive.ObjectIDFromHex(auctionID)
	if err != nil {
		return err
	}

	collection := as.mongoClient.GetCollection("auctions")
	_, err = collection.UpdateOne(
		context.Background(),
		bson.M{"_id": objectID},
		bson.M{
			"$set": bson.M{
				"status":    "ended",
				"updatedAt": time.Now(),
			},
		},
	)
	return err
}
