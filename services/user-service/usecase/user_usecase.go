package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/wayar/golang-monorepo-multiservice-starter/services/user-service/domain"
)

// UserUsecase handles user business logic
type UserUsecase struct {
	userRepo domain.UserRepository
}

// NewUserUsecase creates a new UserUsecase
func NewUserUsecase(userRepo domain.UserRepository) *UserUsecase {
	return &UserUsecase{
		userRepo: userRepo,
	}
}

// CreateUser creates a new user
func (u *UserUsecase) CreateUser(ctx context.Context, email, name, password string) (*domain.User, error) {
	// Check if user already exists
	existing, _ := u.userRepo.GetByEmail(ctx, email)
	if existing != nil {
		return nil, fmt.Errorf("user with email %s already exists", email)
	}

	user := &domain.User{
		ID:        uuid.New().String(),
		Email:     email,
		Name:      name,
		Password:  password, // In production, hash the password
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := u.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

// GetUser retrieves a user by ID
func (u *UserUsecase) GetUser(ctx context.Context, id string) (*domain.User, error) {
	user, err := u.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return user, nil
}

// ListUsers retrieves a list of users
func (u *UserUsecase) ListUsers(ctx context.Context, limit, offset int) ([]*domain.User, error) {
	users, err := u.userRepo.List(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	return users, nil
}

// UpdateUser updates user information
func (u *UserUsecase) UpdateUser(ctx context.Context, id, name, email string) (*domain.User, error) {
	user, err := u.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	if name != "" {
		user.Name = name
	}
	if email != "" {
		user.Email = email
	}
	user.UpdatedAt = time.Now()

	if err := u.userRepo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return user, nil
}

// DeleteUser deletes a user
func (u *UserUsecase) DeleteUser(ctx context.Context, id string) error {
	if err := u.userRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}
