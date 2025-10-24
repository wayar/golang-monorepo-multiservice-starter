package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/wayar/golang-monorepo-multiservice-starter/services/user-service/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockUserRepository is a mock implementation of UserRepository
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *domain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) List(ctx context.Context, limit, offset int) ([]*domain.User, error) {
	args := m.Called(ctx, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.User), args.Error(1)
}

func (m *MockUserRepository) Update(ctx context.Context, user *domain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestCreateUser_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	usecase := NewUserUsecase(mockRepo)

	ctx := context.Background()
	email := "test@example.com"
	name := "Test User"
	password := "password123"

	// Mock GetByEmail to return nil (user doesn't exist)
	mockRepo.On("GetByEmail", ctx, email).Return(nil, nil)
	
	// Mock Create to return success
	mockRepo.On("Create", ctx, mock.AnythingOfType("*domain.User")).Return(nil)

	user, err := usecase.CreateUser(ctx, email, name, password)

	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, email, user.Email)
	assert.Equal(t, name, user.Name)
	mockRepo.AssertExpectations(t)
}

func TestCreateUser_EmailExists(t *testing.T) {
	mockRepo := new(MockUserRepository)
	usecase := NewUserUsecase(mockRepo)

	ctx := context.Background()
	email := "existing@example.com"
	name := "Test User"
	password := "password123"

	existingUser := &domain.User{
		ID:    "123",
		Email: email,
		Name:  "Existing User",
	}

	// Mock GetByEmail to return existing user
	mockRepo.On("GetByEmail", ctx, email).Return(existingUser, nil)

	user, err := usecase.CreateUser(ctx, email, name, password)

	assert.Error(t, err)
	assert.Nil(t, user)
	assert.Contains(t, err.Error(), "already exists")
	mockRepo.AssertExpectations(t)
}

func TestGetUser_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	usecase := NewUserUsecase(mockRepo)

	ctx := context.Background()
	userID := "123"

	expectedUser := &domain.User{
		ID:    userID,
		Email: "test@example.com",
		Name:  "Test User",
	}

	mockRepo.On("GetByID", ctx, userID).Return(expectedUser, nil)

	user, err := usecase.GetUser(ctx, userID)

	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, expectedUser.ID, user.ID)
	assert.Equal(t, expectedUser.Email, user.Email)
	mockRepo.AssertExpectations(t)
}

func TestGetUser_NotFound(t *testing.T) {
	mockRepo := new(MockUserRepository)
	usecase := NewUserUsecase(mockRepo)

	ctx := context.Background()
	userID := "nonexistent"

	mockRepo.On("GetByID", ctx, userID).Return(nil, errors.New("user not found"))

	user, err := usecase.GetUser(ctx, userID)

	assert.Error(t, err)
	assert.Nil(t, user)
	mockRepo.AssertExpectations(t)
}

func TestListUsers_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	usecase := NewUserUsecase(mockRepo)

	ctx := context.Background()
	limit := 10
	offset := 0

	expectedUsers := []*domain.User{
		{ID: "1", Email: "user1@example.com", Name: "User 1"},
		{ID: "2", Email: "user2@example.com", Name: "User 2"},
	}

	mockRepo.On("List", ctx, limit, offset).Return(expectedUsers, nil)

	users, err := usecase.ListUsers(ctx, limit, offset)

	assert.NoError(t, err)
	assert.NotNil(t, users)
	assert.Len(t, users, 2)
	mockRepo.AssertExpectations(t)
}

func TestUpdateUser_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	usecase := NewUserUsecase(mockRepo)

	ctx := context.Background()
	userID := "123"
	newName := "Updated Name"
	newEmail := "updated@example.com"

	existingUser := &domain.User{
		ID:    userID,
		Email: "old@example.com",
		Name:  "Old Name",
	}

	mockRepo.On("GetByID", ctx, userID).Return(existingUser, nil)
	mockRepo.On("Update", ctx, mock.AnythingOfType("*domain.User")).Return(nil)

	user, err := usecase.UpdateUser(ctx, userID, newName, newEmail)

	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, newName, user.Name)
	assert.Equal(t, newEmail, user.Email)
	mockRepo.AssertExpectations(t)
}

func TestDeleteUser_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	usecase := NewUserUsecase(mockRepo)

	ctx := context.Background()
	userID := "123"

	mockRepo.On("Delete", ctx, userID).Return(nil)

	err := usecase.DeleteUser(ctx, userID)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestDeleteUser_Error(t *testing.T) {
	mockRepo := new(MockUserRepository)
	usecase := NewUserUsecase(mockRepo)

	ctx := context.Background()
	userID := "123"

	mockRepo.On("Delete", ctx, userID).Return(errors.New("delete failed"))

	err := usecase.DeleteUser(ctx, userID)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to delete user")
	mockRepo.AssertExpectations(t)
}
