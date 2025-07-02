package clients

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoClient struct {
	Client   *mongo.Client
	Database *mongo.Database
}

// MongoDB alias for backward compatibility
type MongoDB = MongoClient

func NewMongoClient(uri, dbName string) (*MongoClient, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(uri)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, err
	}

	// Test the connection
	err = client.Ping(ctx, nil)
	if err != nil {
		return nil, err
	}

	log.Println("Connected to MongoDB!")

	database := client.Database(dbName)

	return &MongoClient{
		Client:   client,
		Database: database,
	}, nil
}

// NewMongoDB creates a new MongoDB client using environment variables
// This provides backward compatibility with the old database package
func NewMongoDB() *MongoClient {
	mongoURI := os.Getenv("MONGODB_URI")
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017"
	}

	dbName := os.Getenv("MONGODB_NAME")
	if dbName == "" {
		dbName = "hausr"
	}

	client, err := NewMongoClient(mongoURI, dbName)
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}

	fmt.Println("Connected to MongoDB successfully")
	return client
}

func (mc *MongoClient) GetCollection(collectionName string) *mongo.Collection {
	return mc.Database.Collection(collectionName)
}

func (mc *MongoClient) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return mc.Client.Disconnect(ctx)
}

// Disconnect is an alias for Close for backward compatibility
func (mc *MongoClient) Disconnect() {
	if err := mc.Close(); err != nil {
		log.Printf("Error disconnecting from MongoDB: %v", err)
	} else {
		fmt.Println("Disconnected from MongoDB")
	}
}

// Collection names constants
const (
	PropertiesCollection   = "properties"
	UsersCollection        = "users"
	AuctionsCollection     = "auctions"
	TransactionsCollection = "transactions"
	BidsCollection         = "bids"
)
