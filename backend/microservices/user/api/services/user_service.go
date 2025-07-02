package services

import (
	"backend/microservices/user/api/models"
	"backend/shared/clients"
	sharedModels "backend/shared/models"
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	mongoClient *clients.MongoClient
}

func NewUserService(mongoClient *clients.MongoClient) *UserService {
	return &UserService{
		mongoClient: mongoClient,
	}
}

func (us *UserService) RegisterUser(req *models.UserRegistrationRequest) (*sharedModels.User, error) {
	// Check if user already exists
	collection := us.mongoClient.GetCollection("users")
	var existingUser sharedModels.User
	err := collection.FindOne(context.Background(), bson.M{"email": req.Email}).Decode(&existingUser)
	if err == nil {
		return nil, errors.New("user already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &sharedModels.User{
		ID:       primitive.NewObjectID(),
		Email:    req.Email,
		Password: string(hashedPassword),
		Role:     sharedModels.UserRoleBuyer, // Default role
		Status:   sharedModels.UserStatusActive,
		Profile: sharedModels.UserProfile{
			FirstName: req.FirstName,
			LastName:  req.LastName,
			Phone:     req.Phone,
		},
		Preferences: sharedModels.UserPreferences{
			Currency:           "USD",
			Language:           "en",
			Notifications:      true,
			EmailNotifications: true,
			SMSNotifications:   false,
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	_, err = collection.InsertOne(context.Background(), user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (us *UserService) LoginUser(req *models.UserLoginRequest) (*sharedModels.User, error) {
	collection := us.mongoClient.GetCollection("users")
	var user sharedModels.User
	err := collection.FindOne(context.Background(), bson.M{"email": req.Email}).Decode(&user)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	// Verify password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	return &user, nil
}

func (us *UserService) GetUserByID(id string) (*sharedModels.User, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	collection := us.mongoClient.GetCollection("users")
	var user sharedModels.User
	err = collection.FindOne(context.Background(), bson.M{"_id": objectID}).Decode(&user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (us *UserService) UpdateUser(id string, updates map[string]interface{}) (*sharedModels.User, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	updates["updatedAt"] = time.Now()
	
	collection := us.mongoClient.GetCollection("users")
	_, err = collection.UpdateOne(
		context.Background(),
		bson.M{"_id": objectID},
		bson.M{"$set": updates},
	)
	if err != nil {
		return nil, err
	}

	return us.GetUserByID(id)
}

func (us *UserService) DeleteUser(id string) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	collection := us.mongoClient.GetCollection("users")
	_, err = collection.DeleteOne(context.Background(), bson.M{"_id": objectID})
	return err
}
