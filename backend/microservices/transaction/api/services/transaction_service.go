package services

import (
	"backend/microservices/transaction/api/models"
	"backend/shared/clients"
	sharedModels "backend/shared/models"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type TransactionService struct {
	mongoClient *clients.MongoClient
}

func NewTransactionService(mongoClient *clients.MongoClient) *TransactionService {
	return &TransactionService{
		mongoClient: mongoClient,
	}
}

func (ts *TransactionService) CreateTransaction(req *models.TransactionRequest) (*sharedModels.Transaction, error) {
	propertyID, err := primitive.ObjectIDFromHex(req.PropertyID)
	if err != nil {
		return nil, err
	}

	buyerID, err := primitive.ObjectIDFromHex(req.BuyerID)
	if err != nil {
		return nil, err
	}

	sellerID, err := primitive.ObjectIDFromHex(req.SellerID)
	if err != nil {
		return nil, err
	}

	transaction := &sharedModels.Transaction{
		ID:              primitive.NewObjectID(),
		PropertyID:      propertyID,
		BuyerID:         buyerID,
		SellerID:        sellerID,
		TransactionType: req.TransactionType,
		Amount:          req.Amount,
		Status:          "pending",
		StartDate:       req.StartDate,
		EndDate:         req.EndDate,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	collection := ts.mongoClient.GetCollection("transactions")
	_, err = collection.InsertOne(context.Background(), transaction)
	if err != nil {
		return nil, err
	}

	return transaction, nil
}

func (ts *TransactionService) GetTransactions(page, limit int, filters map[string]interface{}) (*models.TransactionListResponse, error) {
	collection := ts.mongoClient.GetCollection("transactions")
	
	// Build filter
	filter := bson.M{}
	if status, ok := filters["status"]; ok {
		filter["status"] = status
	}
	if transactionType, ok := filters["transactionType"]; ok {
		filter["transactionType"] = transactionType
	}
	if buyerID, ok := filters["buyerId"]; ok {
		if objID, err := primitive.ObjectIDFromHex(buyerID.(string)); err == nil {
			filter["buyerId"] = objID
		}
	}
	if sellerID, ok := filters["sellerId"]; ok {
		if objID, err := primitive.ObjectIDFromHex(sellerID.(string)); err == nil {
			filter["sellerId"] = objID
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
	findOptions.SetSort(bson.D{{"createdAt", -1}})

	cursor, err := collection.Find(context.Background(), filter, findOptions)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var transactions []sharedModels.Transaction
	if err = cursor.All(context.Background(), &transactions); err != nil {
		return nil, err
	}

	return &models.TransactionListResponse{
		Transactions: transactions,
		Total:        total,
		Page:         page,
		Limit:        limit,
	}, nil
}

func (ts *TransactionService) GetTransactionByID(id string) (*sharedModels.Transaction, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	collection := ts.mongoClient.GetCollection("transactions")
	var transaction sharedModels.Transaction
	err = collection.FindOne(context.Background(), bson.M{"_id": objectID}).Decode(&transaction)
	if err != nil {
		return nil, err
	}

	return &transaction, nil
}

func (ts *TransactionService) UpdateTransactionStatus(id, status string) (*sharedModels.Transaction, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	collection := ts.mongoClient.GetCollection("transactions")
	_, err = collection.UpdateOne(
		context.Background(),
		bson.M{"_id": objectID},
		bson.M{
			"$set": bson.M{
				"status":    status,
				"updatedAt": time.Now(),
			},
		},
	)
	if err != nil {
		return nil, err
	}

	return ts.GetTransactionByID(id)
}

func (ts *TransactionService) GetTransactionsByUser(userID string, userType string) ([]sharedModels.Transaction, error) {
	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, err
	}

	collection := ts.mongoClient.GetCollection("transactions")
	var filter bson.M
	
	switch userType {
	case "buyer":
		filter = bson.M{"buyerId": objectID}
	case "seller":
		filter = bson.M{"sellerId": objectID}
	default:
		filter = bson.M{
			"$or": []bson.M{
				{"buyerId": objectID},
				{"sellerId": objectID},
			},
		}
	}

	findOptions := options.Find()
	findOptions.SetSort(bson.D{{"createdAt", -1}})

	cursor, err := collection.Find(context.Background(), filter, findOptions)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var transactions []sharedModels.Transaction
	if err = cursor.All(context.Background(), &transactions); err != nil {
		return nil, err
	}

	return transactions, nil
}
