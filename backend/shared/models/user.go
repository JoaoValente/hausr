package models

import (
	"time"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserRole string
type UserStatus string

const (
	UserRoleBuyer  UserRole = "buyer"
	UserRoleSeller UserRole = "seller"
	UserRoleAgent  UserRole = "agent"
	UserRoleAdmin  UserRole = "admin"
)

const (
	UserStatusActive   UserStatus = "active"
	UserStatusInactive UserStatus = "inactive"
	UserStatusSuspended UserStatus = "suspended"
)

type UserProfile struct {
	FirstName   string `json:"firstName" bson:"firstName"`
	LastName    string `json:"lastName" bson:"lastName"`
	Phone       string `json:"phone" bson:"phone"`
	Avatar      string `json:"avatar,omitempty" bson:"avatar,omitempty"`
	Bio         string `json:"bio,omitempty" bson:"bio,omitempty"`
	DateOfBirth time.Time `json:"dateOfBirth,omitempty" bson:"dateOfBirth,omitempty"`
}

type UserPreferences struct {
	Currency           string   `json:"currency" bson:"currency"`
	Language           string   `json:"language" bson:"language"`
	Notifications      bool     `json:"notifications" bson:"notifications"`
	EmailNotifications bool     `json:"emailNotifications" bson:"emailNotifications"`
	SMSNotifications   bool     `json:"smsNotifications" bson:"smsNotifications"`
	PreferredLocations []string `json:"preferredLocations" bson:"preferredLocations"`
}

type AgentInfo struct {
	LicenseNumber string    `json:"licenseNumber" bson:"licenseNumber"`
	Agency        string    `json:"agency" bson:"agency"`
	YearsOfExp    int       `json:"yearsOfExp" bson:"yearsOfExp"`
	Specialties   []string  `json:"specialties" bson:"specialties"`
	Rating        float64   `json:"rating" bson:"rating"`
	ReviewCount   int       `json:"reviewCount" bson:"reviewCount"`
	IsVerified    bool      `json:"isVerified" bson:"isVerified"`
	VerifiedAt    time.Time `json:"verifiedAt,omitempty" bson:"verifiedAt,omitempty"`
}

type User struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Email       string             `json:"email" bson:"email"`
	Password    string             `json:"-" bson:"password"` // Never include in JSON responses
	Role        UserRole           `json:"role" bson:"role"`
	Status      UserStatus         `json:"status" bson:"status"`
	Profile     UserProfile        `json:"profile" bson:"profile"`
	Preferences UserPreferences    `json:"preferences" bson:"preferences"`
	AgentInfo   *AgentInfo         `json:"agentInfo,omitempty" bson:"agentInfo,omitempty"`
	CreatedAt   time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt" bson:"updatedAt"`
	LastLoginAt time.Time          `json:"lastLoginAt" bson:"lastLoginAt"`
	IsVerified  bool               `json:"isVerified" bson:"isVerified"`
	VerifiedAt  time.Time          `json:"verifiedAt,omitempty" bson:"verifiedAt,omitempty"`
}

type UserRegistrationRequest struct {
	Email           string      `json:"email" binding:"required,email"`
	Password        string      `json:"password" binding:"required,min=8"`
	Role            UserRole    `json:"role" binding:"required"`
	Profile         UserProfile `json:"profile" binding:"required"`
	AgentInfo       *AgentInfo  `json:"agentInfo,omitempty"`
}

type UserLoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type UserUpdateRequest struct {
	Profile     *UserProfile     `json:"profile,omitempty"`
	Preferences *UserPreferences `json:"preferences,omitempty"`
	AgentInfo   *AgentInfo       `json:"agentInfo,omitempty"`
}

type UserResponse struct {
	ID          primitive.ObjectID `json:"id"`
	Email       string             `json:"email"`
	Role        UserRole           `json:"role"`
	Status      UserStatus         `json:"status"`
	Profile     UserProfile        `json:"profile"`
	Preferences UserPreferences    `json:"preferences"`
	AgentInfo   *AgentInfo         `json:"agentInfo,omitempty"`
	CreatedAt   time.Time          `json:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt"`
	LastLoginAt time.Time          `json:"lastLoginAt"`
	IsVerified  bool               `json:"isVerified"`
	VerifiedAt  time.Time          `json:"verifiedAt,omitempty"`
}

type AuthResponse struct {
	Token        string       `json:"token"`
	RefreshToken string       `json:"refreshToken"`
	User         UserResponse `json:"user"`
	ExpiresAt    time.Time    `json:"expiresAt"`
}

type PasswordResetRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type PasswordResetConfirmRequest struct {
	Token       string `json:"token" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required,min=8"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"currentPassword" binding:"required"`
	NewPassword     string `json:"newPassword" binding:"required,min=8"`
}
