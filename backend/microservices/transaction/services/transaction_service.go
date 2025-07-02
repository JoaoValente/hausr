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

type TransactionService struct {
	db        *database.MongoDB
	publisher *events.EventPublisher
}

func NewTransactionService(db *database.MongoDB, publisher *events.EventPublisher) *TransactionService {
	return &TransactionService{
		db:        db,
		publisher: publisher,
	}
}

func (ts *TransactionService) CreateTransaction(ctx context.Context, req *models.TransactionCreateRequest, sellerID string) (*models.Transaction, error) {
	sellerObjectID, err := primitive.ObjectIDFromHex(sellerID)
	if err != nil {
		return nil, fmt.Errorf("invalid seller ID: %w", err)
	}

	// Create escrow details if requested
	var escrowDetails *models.EscrowDetails
	if req.UseEscrow {
		escrowDetails = &models.EscrowDetails{
			EscrowID:   fmt.Sprintf("ESC_%d", time.Now().Unix()),
			Provider:   req.EscrowProvider,
			Amount:     req.Amount,
			IsReleased: false,
		}
	}

	transaction := &models.Transaction{
		ID:         primitive.NewObjectID(),
		PropertyID: req.PropertyID,
		BuyerID:    req.BuyerID,
		SellerID:   sellerObjectID,
		AuctionID:  req.AuctionID,
		Type:       req.Type,
		Status:     models.TransactionStatusPending,
		Amount:     req.Amount,
		Currency:   req.Currency,
		PaymentDetails: models.PaymentDetails{
			Method:   req.PaymentMethod,
			Status:   models.PaymentStatusPending,
			Amount:   req.Amount,
			Currency: req.Currency,
		},
		EscrowDetails:  escrowDetails,
		ContractTerms:  req.ContractTerms,
		Notes:          req.Notes,
		ScheduledDate:  req.ScheduledDate,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	collection := ts.db.GetCollection(database.TransactionsCollection)
	_, err = collection.InsertOne(ctx, transaction)
	if err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// Publish event
	if ts.publisher != nil {
		eventData := map[string]interface{}{
			"transactionId": transaction.ID.Hex(),
			"propertyId":    transaction.PropertyID.Hex(),
			"buyerId":       transaction.BuyerID.Hex(),
			"sellerId":      transaction.SellerID.Hex(),
			"amount":        transaction.Amount,
			"type":          transaction.Type,
		}
		ts.publisher.PublishEvent(models.EventTransactionCreated, eventData)
	}

	return transaction, nil
}

func (ts *TransactionService) GetTransaction(ctx context.Context, id string) (*models.Transaction, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid transaction ID: %w", err)
	}

	collection := ts.db.GetCollection(database.TransactionsCollection)
	var transaction models.Transaction
	err = collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&transaction)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("transaction not found")
		}
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}

	return &transaction, nil
}

func (ts *TransactionService) UpdateTransaction(ctx context.Context, id string, req *models.TransactionUpdateRequest) (*models.Transaction, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid transaction ID: %w", err)
	}

	updateData := bson.M{"updatedAt": time.Now()}
	
	if req.Status != nil {
		updateData["status"] = *req.Status
	}
	if req.PaymentMethod != nil {
		updateData["paymentDetails.method"] = *req.PaymentMethod
	}
	if req.ContractTerms != nil {
		updateData["contractTerms"] = *req.ContractTerms
	}
	if req.Notes != nil {
		updateData["notes"] = *req.Notes
	}
	if req.ScheduledDate != nil {
		updateData["scheduledDate"] = *req.ScheduledDate
	}

	collection := ts.db.GetCollection(database.TransactionsCollection)
	filter := bson.M{"_id": objectID}
	update := bson.M{"$set": updateData}

	var transaction models.Transaction
	err = collection.FindOneAndUpdate(ctx, filter, update, options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&transaction)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("transaction not found")
		}
		return nil, fmt.Errorf("failed to update transaction: %w", err)
	}

	return &transaction, nil
}

func (ts *TransactionService) ProcessPayment(ctx context.Context, req *models.PaymentRequest) error {
	objectID, err := primitive.ObjectIDFromHex(req.TransactionID.Hex())
	if err != nil {
		return fmt.Errorf("invalid transaction ID: %w", err)
	}

	// Get transaction
	transaction, err := ts.GetTransaction(ctx, objectID.Hex())
	if err != nil {
		return err
	}

	if transaction.Status != models.TransactionStatusPending {
		return fmt.Errorf("transaction is not in pending status")
	}

	// Simulate payment processing
	// In a real implementation, this would integrate with payment processors
	paymentSuccess := true // Simulate success
	processorTxnID := fmt.Sprintf("PAY_%d", time.Now().Unix())

	updateData := bson.M{
		"updatedAt": time.Now(),
	}

	if paymentSuccess {
		updateData["paymentDetails.status"] = models.PaymentStatusCompleted
		updateData["paymentDetails.processorTxnId"] = processorTxnID
		updateData["paymentDetails.processedAt"] = time.Now()
		updateData["status"] = models.TransactionStatusConfirmed
	} else {
		updateData["paymentDetails.status"] = models.PaymentStatusFailed
		updateData["paymentDetails.failureReason"] = "Payment processing failed"
		updateData["status"] = models.TransactionStatusFailed
	}

	collection := ts.db.GetCollection(database.TransactionsCollection)
	filter := bson.M{"_id": objectID}
	update := bson.M{"$set": updateData}

	_, err = collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	// Publish event
	if ts.publisher != nil && paymentSuccess {
		eventData := map[string]interface{}{
			"transactionId":   transaction.ID.Hex(),
			"processorTxnId":  processorTxnID,
			"amount":          transaction.Amount,
			"paymentMethod":   req.PaymentMethod,
		}
		ts.publisher.PublishEvent(models.EventPaymentProcessed, eventData)
	}

	return nil
}

func (ts *TransactionService) CompleteTransaction(ctx context.Context, transactionID string) error {
	objectID, err := primitive.ObjectIDFromHex(transactionID)
	if err != nil {
		return fmt.Errorf("invalid transaction ID: %w", err)
	}

	// Get transaction
	transaction, err := ts.GetTransaction(ctx, transactionID)
	if err != nil {
		return err
	}

	if transaction.Status != models.TransactionStatusConfirmed {
		return fmt.Errorf("transaction must be confirmed before completion")
	}

	updateData := bson.M{
		"status":      models.TransactionStatusCompleted,
		"completedAt": time.Now(),
		"updatedAt":   time.Now(),
	}

	collection := ts.db.GetCollection(database.TransactionsCollection)
	filter := bson.M{"_id": objectID}
	update := bson.M{"$set": updateData}

	_, err = collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to complete transaction: %w", err)
	}

	// Publish event
	if ts.publisher != nil {
		eventData := map[string]interface{}{
			"transactionId": transaction.ID.Hex(),
			"propertyId":    transaction.PropertyID.Hex(),
			"buyerId":       transaction.BuyerID.Hex(),
			"sellerId":      transaction.SellerID.Hex(),
			"amount":        transaction.Amount,
		}
		ts.publisher.PublishEvent(models.EventTransactionCompleted, eventData)
	}

	return nil
}

func (ts *TransactionService) SearchTransactions(ctx context.Context, req *models.TransactionSearchRequest) (*models.TransactionSearchResponse, error) {
	collection := ts.db.GetCollection(database.TransactionsCollection)

	// Build filter
	filter := bson.M{}
	
	if req.Filter.Status != nil {
		filter["status"] = *req.Filter.Status
	}

	if req.Filter.Type != nil {
		filter["type"] = *req.Filter.Type
	}

	if req.Filter.BuyerID != nil {
		buyerObjectID, err := primitive.ObjectIDFromHex(*req.Filter.BuyerID)
		if err == nil {
			filter["buyerId"] = buyerObjectID
		}
	}

	if req.Filter.SellerID != nil {
		sellerObjectID, err := primitive.ObjectIDFromHex(*req.Filter.SellerID)
		if err == nil {
			filter["sellerId"] = sellerObjectID
		}
	}

	if req.Filter.PropertyID != nil {
		propertyObjectID, err := primitive.ObjectIDFromHex(*req.Filter.PropertyID)
		if err == nil {
			filter["propertyId"] = propertyObjectID
		}
	}

	if req.Filter.MinAmount != nil {
		filter["amount"] = bson.M{"$gte": *req.Filter.MinAmount}
	}
	if req.Filter.MaxAmount != nil {
		if filter["amount"] == nil {
			filter["amount"] = bson.M{}
		}
		filter["amount"].(bson.M)["$lte"] = *req.Filter.MaxAmount
	}

	if req.Filter.DateFrom != nil {
		filter["createdAt"] = bson.M{"$gte": *req.Filter.DateFrom}
	}
	if req.Filter.DateTo != nil {
		if filter["createdAt"] == nil {
			filter["createdAt"] = bson.M{}
		}
		filter["createdAt"].(bson.M)["$lte"] = *req.Filter.DateTo
	}

	// Count total documents
	total, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to count transactions: %w", err)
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
		return nil, fmt.Errorf("failed to search transactions: %w", err)
	}
	defer cursor.Close(ctx)

	var transactions []models.Transaction
	if err = cursor.All(ctx, &transactions); err != nil {
		return nil, fmt.Errorf("failed to decode transactions: %w", err)
	}

	totalPages := int((total + int64(limit) - 1) / int64(limit))

	return &models.TransactionSearchResponse{
		Transactions: transactions,
		Total:        total,
		Page:         page,
		Limit:        limit,
		TotalPages:   totalPages,
	}, nil
}

func (ts *TransactionService) ReleaseEscrow(ctx context.Context, req *models.EscrowReleaseRequest) error {
	objectID, err := primitive.ObjectIDFromHex(req.TransactionID.Hex())
	if err != nil {
		return fmt.Errorf("invalid transaction ID: %w", err)
	}

	// Get transaction
	transaction, err := ts.GetTransaction(ctx, objectID.Hex())
	if err != nil {
		return err
	}

	if transaction.EscrowDetails == nil {
		return fmt.Errorf("transaction does not have escrow")
	}

	if transaction.EscrowDetails.IsReleased {
		return fmt.Errorf("escrow has already been released")
	}

	updateData := bson.M{
		"escrowDetails.isReleased":  true,
		"escrowDetails.releasedAt":  time.Now(),
		"escrowDetails.releasedToId": req.ReleaseToID,
		"updatedAt":                 time.Now(),
	}

	collection := ts.db.GetCollection(database.TransactionsCollection)
	filter := bson.M{"_id": objectID}
	update := bson.M{"$set": updateData}

	_, err = collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to release escrow: %w", err)
	}

	return nil
}

func (ts *TransactionService) GetTransactionsByUser(ctx context.Context, userID string, userType string) ([]models.Transaction, error) {
	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}

	collection := ts.db.GetCollection(database.TransactionsCollection)
	
	var filter bson.M
	switch userType {
	case "buyer":
		filter = bson.M{"buyerId": userObjectID}
	case "seller":
		filter = bson.M{"sellerId": userObjectID}
	default:
		filter = bson.M{"$or": []bson.M{
			{"buyerId": userObjectID},
			{"sellerId": userObjectID},
		}}
	}

	findOptions := options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}})

	cursor, err := collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to get user transactions: %w", err)
	}
	defer cursor.Close(ctx)

	var transactions []models.Transaction
	if err = cursor.All(ctx, &transactions); err != nil {
		return nil, fmt.Errorf("failed to decode transactions: %w", err)
	}

	return transactions, nil
}
