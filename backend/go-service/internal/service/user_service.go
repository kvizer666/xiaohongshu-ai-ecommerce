package service

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
	"github.com/yourusername/xiaohongshu-ai-ecommerce/internal/model"
	"github.com/yourusername/xiaohongshu-ai-ecommerce/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

// UserService handles user business logic
type UserService struct {
	repo  *repository.UserRepository
	redis *redis.Client
}

// NewUserService creates a new user service
func NewUserService(repo *repository.UserRepository, redis *redis.Client) *UserService {
	return &UserService{
		repo:  repo,
		redis: redis,
	}
}

// Register registers a new user
func (s *UserService) Register(ctx context.Context, req *model.RegisterRequest) (*model.LoginResponse, error) {
	// Check if user exists
	_, err := s.repo.GetByEmail(ctx, req.Email)
	if err == nil {
		return nil, errors.New("email already registered")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Create user
	user := &model.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		Role:         req.Role,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	// Generate JWT token
	token, expiresAt, err := s.generateToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}

	return &model.LoginResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      user.ToProfile(),
	}, nil
}

// Login authenticates a user
func (s *UserService) Login(ctx context.Context, req *model.LoginRequest) (*model.LoginResponse, error) {
	user, err := s.repo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid email or password")
	}

	// Generate JWT token
	token, expiresAt, err := s.generateToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}

	return &model.LoginResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      user.ToProfile(),
	}, nil
}

// GetByID gets a user by ID
func (s *UserService) GetByID(ctx context.Context, id int64) (*model.User, error) {
	return s.repo.GetByID(ctx, id)
}

// Update updates a user's profile
func (s *UserService) Update(ctx context.Context, id int64, updates map[string]interface{}) (*model.User, error) {
	return s.repo.Update(ctx, id, updates)
}

// generateToken generates a JWT token
func (s *UserService) generateToken(userID int64, role string) (string, time.Time, error) {
	expiresAt := time.Now().Add(168 * time.Hour) // 7 days
	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"exp":     expiresAt.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte("your-secret-key-change-in-production"))
	if err != nil {
		return "", time.Time{}, err
	}

	return tokenString, expiresAt, nil
}
