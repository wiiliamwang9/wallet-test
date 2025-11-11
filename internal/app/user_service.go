package app

import (
	"context"

	"github.com/web3-wallet/wallet-service/internal/model"
	"github.com/web3-wallet/wallet-service/internal/repository"
)

// UserService handles business logic for user operations
type UserService struct {
	userRepo *repository.UserRepository
}

// NewUserService creates a new user service instance
func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

// CreateUser creates a new user
func (s *UserService) CreateUser(ctx context.Context, username string) (*model.User, error) {
	// Validate username
	if username == "" {
		return nil, model.ErrInvalidUsername
	}

	// Check if user already exists
	existingUser, err := s.userRepo.GetByUsername(ctx, username)
	if err == nil && existingUser != nil {
		return nil, model.ErrUserExists
	}

	// Create the user
	user, err := s.userRepo.Create(ctx, username)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// GetUser retrieves a user by ID
func (s *UserService) GetUser(ctx context.Context, id int64) (*model.User, error) {
	if id <= 0 {
		return nil, model.ErrInvalidUserID
	}

	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// GetUserByUsername retrieves a user by username
func (s *UserService) GetUserByUsername(ctx context.Context, username string) (*model.User, error) {
	if username == "" {
		return nil, model.ErrInvalidUsername
	}

	user, err := s.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return nil, err
	}

	return user, nil
}
