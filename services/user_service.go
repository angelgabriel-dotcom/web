package services

import (
	"errors"
	"fmt"

	"web/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// --- Custom Error Types ---

// ValidationError is returned when business-rule validation fails
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
}

// ErrUserAlreadyExists is returned when a duplicate user is detected
var ErrUserAlreadyExists = &ValidationError{
	Field:   "email",
	Message: "a user with this email already exists",
}

// --- User Service ---

type UserService struct {
	db *gorm.DB
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

// CreateUser hashes the password and persists a new user.
// Returns a ValidationError if the user already exists, or a standard error on DB/hash failure.
func (s *UserService) CreateUser(input models.CreateUserInput) (*models.UserResponse, error) {
	// 1. Check for existing user (by email or username)
	var existing models.User
	result := s.db.Where("email = ? OR username = ?", input.Email, input.Username).First(&existing)
	if result.Error == nil {
		// Record found — duplicate
		if existing.Email == input.Email {
			return nil, ErrUserAlreadyExists
		}
		return nil, &ValidationError{Field: "username", Message: "username is already taken"}
	}
	if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		// Unexpected DB error
		return nil, fmt.Errorf("database error during lookup: %w", result.Error)
	}

	// 2. Hash the password using bcrypt (cost 12 — good balance of security/speed)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), 12)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// 3. Build and save the user
	user := models.User{
		Username: input.Username,
		Email:    input.Email,
		Password: string(hashedPassword),
		Role:     models.RoleMember,
	}

	if err := s.db.Create(&user).Error; err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// 4. Return safe public response (no password field)
	response := &models.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
	}

	return response, nil
}
