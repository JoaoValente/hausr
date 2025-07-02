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
	"backend/shared/database"
	"backend/shared/events"
)

type AuctionService struct {
	db        *database.MongoDB
	publisher *events.EventPublisher
}

func NewAuctionService(db *database.MongoDB, publisher *events.EventPublisher) *AuctionService {
	return &AuctionService{
		db:        db,
		publisher: publisher,
	}
}

func (as *AuctionService) CreateAuction(ctx context.Context, req *models.AuctionCreateRequest, sellerID string) (*models.Auction, error) {
	sellerObjectID, err := primitive.ObjectIDFromHex(sellerID)
	if err != nil {
		return nil, fmt.Errorf("invalid seller ID: %w", err)
	}

	// Validate auction times
	if req.EndTime.Before(req.StartTime) {
		return nil, fmt.Errorf("end time must be after start time")
	}

	if req.StartTime.Before(time.Now()) {
		return nil, fmt.Errorf("start time must be in the future")
	}

	auction := &models.Auction{
		ID:           primitive.NewObjectID(),
		PropertyID:   req.PropertyID,
		SellerID:     sellerObjectID,
		Title:        req.Title,
		Description:  req.Description,
		Type:         req.Type,
		Status:       models.AuctionStatusScheduled,
		StartPrice:   req.StartPrice,
		ReservePrice: req.ReservePrice,
		CurrentBid:   req.StartPrice,
		Bids:         []models.Bid{},
		Settings:     req.Settings,
		StartTime:    req.StartTime,
		EndTime:      req.EndTime,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
		ViewCount:    0,
		BidCount:     0,
		WatchCount:   0,
		IsFeatured:   false,
	}

	collection := as.db.GetCollection(database.AuctionsCollection)
	_, err = collection.InsertOne(ctx, auction)
	if err != nil {
		return nil, fmt.Errorf("failed to create auction: %w", err)
	}

	// Publish event
	if as.publisher != nil {
		eventData := map[string]interface{}{
			"auctionId":  auction.ID.Hex(),
			"propertyId": auction.PropertyID.Hex(),
			"sellerId":   auction.SellerID.Hex(),
			"startPrice": auction.StartPrice,
			"startTime":  auction.StartTime,
			"endTime":    auction.EndTime,
		}
		as.publisher.PublishEvent(models.EventAuctionCreated, eventData)
	}

	return auction, nil
}

func (as *AuctionService) GetAuction(ctx context.Context, id string) (*models.Auction, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid auction ID: %w", err)
	}

	collection := as.db.GetCollection(database.AuctionsCollection)
	var auction models.Auction
	err = collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&auction)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("auction not found")
		}
		return nil, fmt.Errorf("failed to get auction: %w", err)
	}

	// Increment view count
	go as.incrementViewCount(id)

	return &auction, nil
}

func (as *AuctionService) PlaceBid(ctx context.Context, auctionID, bidderID string, amount float64) (*models.Bid, error) {
	auctionObjectID, err := primitive.ObjectIDFromHex(auctionID)
	if err != nil {
		return nil, fmt.Errorf("invalid auction ID: %w", err)
	}

	bidderObjectID, err := primitive.ObjectIDFromHex(bidderID)
	if err != nil {
		return nil, fmt.Errorf("invalid bidder ID: %w", err)
	}

	// Get auction
	collection := as.db.GetCollection(database.AuctionsCollection)
	var auction models.Auction
	err = collection.FindOne(ctx, bson.M{"_id": auctionObjectID}).Decode(&auction)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("auction not found")
		}
		return nil, fmt.Errorf("failed to get auction: %w", err)
	}

	// Validate auction status and timing
	if auction.Status != models.AuctionStatusActive {
		return nil, fmt.Errorf("auction is not active")
	}

	now := time.Now()
	if now.Before(auction.StartTime) {
		return nil, fmt.Errorf("auction has not started yet")
	}

	if now.After(auction.EndTime) {
		return nil, fmt.Errorf("auction has ended")
	}

	// Validate bid amount
	requiredBid := auction.CurrentBid + auction.Settings.BidIncrement
	if amount < requiredBid {
		return nil, fmt.Errorf("bid must be at least %.2f", requiredBid)
	}

	// Check if bidder is the same as seller
	if bidderObjectID == auction.SellerID {
		return nil, fmt.Errorf("seller cannot bid on their own auction")
	}

	// Create bid
	bid := models.Bid{
		ID:        primitive.NewObjectID(),
		BidderID:  bidderObjectID,
		Amount:    amount,
		PlacedAt:  now,
		IsWinning: true,
		IsValid:   true,
	}

	// Mark previous bids as not winning
	for i := range auction.Bids {
		auction.Bids[i].IsWinning = false
	}

	// Add new bid
	auction.Bids = append(auction.Bids, bid)
	auction.CurrentBid = amount
	auction.BidCount++
	auction.UpdatedAt = now
	auction.WinningBid = &bid

	// Auto-extend if configured
	if auction.Settings.AutoExtend {
		timeLeft := auction.EndTime.Sub(now)
		if timeLeft < auction.Settings.ExtensionTime {
			auction.EndTime = now.Add(auction.Settings.ExtensionTime)
		}
	}

	// Update auction
	filter := bson.M{"_id": auctionObjectID}
	update := bson.M{"$set": auction}
	_, err = collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, fmt.Errorf("failed to update auction: %w", err)
	}

	// Publish event
	if as.publisher != nil {
		eventData := map[string]interface{}{
			"auctionId": auction.ID.Hex(),
			"bidderId":  bidderObjectID.Hex(),
			"amount":    amount,
			"newEndTime": auction.EndTime,
		}
		as.publisher.PublishEvent(models.EventBidPlaced, eventData)
	}

	return &bid, nil
}

func (as *AuctionService) SearchAuctions(ctx context.Context, req *models.AuctionSearchRequest) (*models.AuctionSearchResponse, error) {
	collection := as.db.GetCollection(database.AuctionsCollection)

	// Build filter
	filter := bson.M{}
	
	// Text search
	if req.Query != "" {
		filter["$text"] = bson.M{"$search": req.Query}
	}

	// Apply filters
	if req.Filter.Status != nil {
		filter["status"] = *req.Filter.Status
	}

	if req.Filter.Type != nil {
		filter["type"] = *req.Filter.Type
	}

	if req.Filter.MinPrice != nil {
		filter["currentBid"] = bson.M{"$gte": *req.Filter.MinPrice}
	}
	if req.Filter.MaxPrice != nil {
		if filter["currentBid"] == nil {
			filter["currentBid"] = bson.M{}
		}
		filter["currentBid"].(bson.M)["$lte"] = *req.Filter.MaxPrice
	}

	if req.Filter.SellerID != nil {
		sellerObjectID, err := primitive.ObjectIDFromHex(*req.Filter.SellerID)
		if err == nil {
			filter["sellerId"] = sellerObjectID
		}
	}

	if req.Filter.StartAfter != nil {
		filter["startTime"] = bson.M{"$gte": *req.Filter.StartAfter}
	}
	if req.Filter.EndBefore != nil {
		if filter["endTime"] == nil {
			filter["endTime"] = bson.M{}
		}
		filter["endTime"].(bson.M)["$lte"] = *req.Filter.EndBefore
	}

	// Count total documents
	total, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to count auctions: %w", err)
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
	sortField := "endTime"
	sortOrder := 1 // ascending for end time (ending soon first)
	if req.SortBy != "" {
		sortField = req.SortBy
	}
	if req.SortDesc {
		sortOrder = -1
	}

	findOptions := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(limit)).
		SetSort(bson.D{{Key: sortField, Value: sortOrder}})

	cursor, err := collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to search auctions: %w", err)
	}
	defer cursor.Close(ctx)

	var auctions []models.Auction
	if err = cursor.All(ctx, &auctions); err != nil {
		return nil, fmt.Errorf("failed to decode auctions: %w", err)
	}

	totalPages := int((total + int64(limit) - 1) / int64(limit))

	return &models.AuctionSearchResponse{
		Auctions:   auctions,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (as *AuctionService) StartAuction(ctx context.Context, auctionID string) error {
	objectID, err := primitive.ObjectIDFromHex(auctionID)
	if err != nil {
		return fmt.Errorf("invalid auction ID: %w", err)
	}

	collection := as.db.GetCollection(database.AuctionsCollection)
	filter := bson.M{"_id": objectID, "status": models.AuctionStatusScheduled}
	update := bson.M{"$set": bson.M{
		"status":    models.AuctionStatusActive,
		"updatedAt": time.Now(),
	}}

	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to start auction: %w", err)
	}

	if result.MatchedCount == 0 {
		return fmt.Errorf("auction not found or not in scheduled status")
	}

	// Publish event
	if as.publisher != nil {
		eventData := map[string]interface{}{
			"auctionId": auctionID,
		}
		as.publisher.PublishEvent(models.EventAuctionStarted, eventData)
	}

	return nil
}

func (as *AuctionService) EndAuction(ctx context.Context, auctionID string) error {
	objectID, err := primitive.ObjectIDFromHex(auctionID)
	if err != nil {
		return fmt.Errorf("invalid auction ID: %w", err)
	}

	collection := as.db.GetCollection(database.AuctionsCollection)
	filter := bson.M{"_id": objectID, "status": models.AuctionStatusActive}
	update := bson.M{"$set": bson.M{
		"status":    models.AuctionStatusClosed,
		"updatedAt": time.Now(),
	}}

	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to end auction: %w", err)
	}

	if result.MatchedCount == 0 {
		return fmt.Errorf("auction not found or not active")
	}

	// Publish event
	if as.publisher != nil {
		eventData := map[string]interface{}{
			"auctionId": auctionID,
		}
		as.publisher.PublishEvent(models.EventAuctionEnded, eventData)
	}

	return nil
}

func (as *AuctionService) GetUserBidHistory(ctx context.Context, userID string) ([]models.UserBidHistory, error) {
	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}

	collection := as.db.GetCollection(database.AuctionsCollection)
	
	// Find auctions where user has placed bids
	filter := bson.M{"bids.bidderId": userObjectID}
	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get user bid history: %w", err)
	}
	defer cursor.Close(ctx)

	var bidHistory []models.UserBidHistory
	for cursor.Next(ctx) {
		var auction models.Auction
		if err := cursor.Decode(&auction); err != nil {
			continue
		}

		// Find user's bids in this auction
		for _, bid := range auction.Bids {
			if bid.BidderID == userObjectID {
				bidHistory = append(bidHistory, models.UserBidHistory{
					AuctionID:    auction.ID,
					PropertyID:   auction.PropertyID,
					AuctionTitle: auction.Title,
					BidAmount:    bid.Amount,
					PlacedAt:     bid.PlacedAt,
					IsWinning:    bid.IsWinning,
					Status:       auction.Status,
				})
			}
		}
	}

	return bidHistory, nil
}

func (as *AuctionService) incrementViewCount(auctionID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(auctionID)
	if err != nil {
		return
	}

	collection := as.db.GetCollection(database.AuctionsCollection)
	filter := bson.M{"_id": objectID}
	update := bson.M{"$inc": bson.M{"viewCount": 1}}

	collection.UpdateOne(ctx, filter, update)
}
