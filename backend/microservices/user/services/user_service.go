package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
	
	"backend/shared/models"
	"backend/shared/database"
	"backend/shared/events"
)

type UserService struct {
	db        *database.MongoDB
	publisher *events.EventPublisher
}

func NewUserService(db *database.MongoDB, publisher *events.EventPublisher) *UserService {
	return &UserService{
		db:        db,
		publisher: publisher,
	}
}

func (us *UserService) RegisterUser(ctx context.Context, req *models.UserRegistrationRequest) (*models.UserResponse, error) {
	// Check if user already exists
	collection := us.db.GetCollection(database.UsersCollection)
	var existingUser models.User
	err := collection.FindOne(ctx, bson.M{"email": req.Email}).Decode(&existingUser)
	if err == nil {
		return nil, fmt.Errorf("user with email %s already exists", req.Email)
	}
	if err != mongo.ErrNoDocuments {
		return nil, fmt.Errorf("failed to check existing user: %w", err)
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	user := &models.User{
		ID:          primitive.NewObjectID(),
		Email:       req.Email,
		Password:    string(hashedPassword),
		Role:        req.Role,
		Status:      models.UserStatusActive,
		Profile:     req.Profile,
		Preferences: models.UserPreferences{
			Currency:           "USD",
			Language:           "en",
			Notifications:      true,
			EmailNotifications: true,
			SMSNotifications:   false,
		},
		AgentInfo:   req.AgentInfo,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		LastLoginAt: time.Now(),
		IsVerified:  false,
	}

	_, err = collection.InsertOne(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Publish event
	if us.publisher != nil {
		eventData := map[string]interface{}{
			"userId": user.ID.Hex(),
			"email":  user.Email,
			"role":   user.Role,
		}
		us.publisher.PublishEvent(models.EventUserRegistered, eventData)
	}

	return us.toUserResponse(user), nil
}

func (us *UserService) LoginUser(ctx context.Context, req *models.UserLoginRequest) (*models.AuthResponse, error) {
	collection := us.db.GetCollection(database.UsersCollection)
	var user models.User
	err := collection.FindOne(ctx, bson.M{"email": req.Email}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("invalid email or password")
		}
		return nil, fmt.Errorf("failed to find user: %w", err)
	}

	// Check password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return nil, fmt.Errorf("invalid email or password")
	}

	// Update last login
	filter := bson.M{"_id": user.ID}
	update := bson.M{"$set": bson.M{"lastLoginAt": time.Now()}}
	collection.UpdateOne(ctx, filter, update)

	// Generate tokens (simplified - in production use JWT)
	token, err := us.generateToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	refreshToken, err := us.generateToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return &models.AuthResponse{
		Token:        token,
		RefreshToken: refreshToken,
		User:         *us.toUserResponse(&user),
		ExpiresAt:    time.Now().Add(24 * time.Hour), // 24 hours
	}, nil
}

func (us *UserService) GetUser(ctx context.Context, id string) (*models.UserResponse, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}

	collection := us.db.GetCollection(database.UsersCollection)
	var user models.User
	err = collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return us.toUserResponse(&user), nil
}

func (us *UserService) UpdateUser(ctx context.Context, id string, req *models.UserUpdateRequest) (*models.UserResponse, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}

	updateData := bson.M{"updatedAt": time.Now()}
	
	if req.Profile != nil {
		updateData["profile"] = req.Profile
	}
	if req.Preferences != nil {
		updateData["preferences"] = req.Preferences
	}
	if req.AgentInfo != nil {
		updateData["agentInfo"] = req.AgentInfo
	}

	collection := us.db.GetCollection(database.UsersCollection)
	filter := bson.M{"_id": objectID}
	update := bson.M{"$set": updateData}

	var user models.User
	err = collection.FindOneAndUpdate(ctx, filter, update, options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	// Publish event
	if us.publisher != nil {
		eventData := map[string]interface{}{
			"userId":  user.ID.Hex(),
			"changes": updateData,
		}
		us.publisher.PublishEvent(models.EventUserUpdated, eventData)
	}

	return us.toUserResponse(&user), nil
}

func (us *UserService) ChangePassword(ctx context.Context, userID string, req *models.ChangePasswordRequest) error {
	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return fmt.Errorf("invalid user ID: %w", err)
	}

	collection := us.db.GetCollection(database.UsersCollection)
	var user models.User
	err = collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return fmt.Errorf("user not found")
		}
		return fmt.Errorf("failed to find user: %w", err)
	}

	// Check current password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.CurrentPassword))
	if err != nil {
		return fmt.Errorf("current password is incorrect")
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash new password: %w", err)
	}

	// Update password
	filter := bson.M{"_id": objectID}
	update := bson.M{"$set": bson.M{"password": string(hashedPassword), "updatedAt": time.Now()}}

	_, err = collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	return nil
}

func (us *UserService) GetUsersByRole(ctx context.Context, role models.UserRole) ([]models.UserResponse, error) {
	collection := us.db.GetCollection(database.UsersCollection)
	filter := bson.M{"role": role, "status": models.UserStatusActive}

	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get users by role: %w", err)
	}
	defer cursor.Close(ctx)

	var users []models.User
	if err = cursor.All(ctx, &users); err != nil {
		return nil, fmt.Errorf("failed to decode users: %w", err)
	}

	var responses []models.UserResponse
	for _, user := range users {
		responses = append(responses, *us.toUserResponse(&user))
	}

	return responses, nil
}

func (us *UserService) VerifyUser(ctx context.Context, userID string) error {
	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return fmt.Errorf("invalid user ID: %w", err)
	}

	collection := us.db.GetCollection(database.UsersCollection)
	filter := bson.M{"_id": objectID}
	update := bson.M{"$set": bson.M{
		"isVerified": true,
		"verifiedAt": time.Now(),
		"updatedAt":  time.Now(),
	}}

	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to verify user: %w", err)
	}

	if result.MatchedCount == 0 {
		return fmt.Errorf("user not found")
	}

	return nil
}

func (us *UserService) toUserResponse(user *models.User) *models.UserResponse {
	return &models.UserResponse{
		ID:          user.ID,
		Email:       user.Email,
		Role:        user.Role,
		Status:      user.Status,
		Profile:     user.Profile,
		Preferences: user.Preferences,
		AgentInfo:   user.AgentInfo,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		LastLoginAt: user.LastLoginAt,
		IsVerified:  user.IsVerified,
		VerifiedAt:  user.VerifiedAt,
	}
}

func (us *UserService) generateToken() (string, error) {
	// In production, use proper JWT implementation
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
