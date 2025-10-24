package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/wayar/golang-monorepo-multiservice-starter/services/order-service/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockOrderRepository is a mock implementation of OrderRepository
type MockOrderRepository struct {
	mock.Mock
}

func (m *MockOrderRepository) Create(ctx context.Context, order *domain.Order) error {
	args := m.Called(ctx, order)
	return args.Error(0)
}

func (m *MockOrderRepository) GetByID(ctx context.Context, id string) (*domain.Order, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Order), args.Error(1)
}

func (m *MockOrderRepository) GetByUserID(ctx context.Context, userID string) ([]*domain.Order, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Order), args.Error(1)
}

func (m *MockOrderRepository) UpdateStatus(ctx context.Context, id string, status domain.OrderStatus) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

func (m *MockOrderRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestCreateOrder_Success(t *testing.T) {
	mockRepo := new(MockOrderRepository)
	usecase := NewOrderUsecase(mockRepo, nil)

	ctx := context.Background()
	userID := "user123"
	items := []domain.OrderItem{
		{ProductID: "prod1", Name: "Product 1", Quantity: 2, Price: 10.0},
		{ProductID: "prod2", Name: "Product 2", Quantity: 1, Price: 20.0},
	}

	mockRepo.On("Create", ctx, mock.AnythingOfType("*domain.Order")).Return(nil)

	order, err := usecase.CreateOrder(ctx, userID, items)

	assert.NoError(t, err)
	assert.NotNil(t, order)
	assert.Equal(t, userID, order.UserID)
	assert.Equal(t, 40.0, order.Total) // (2*10) + (1*20)
	assert.Equal(t, domain.OrderStatusPending, order.Status)
	mockRepo.AssertExpectations(t)
}

func TestCreateOrder_RepositoryError(t *testing.T) {
	mockRepo := new(MockOrderRepository)
	usecase := NewOrderUsecase(mockRepo, nil)

	ctx := context.Background()
	userID := "user123"
	items := []domain.OrderItem{
		{ProductID: "prod1", Name: "Product 1", Quantity: 1, Price: 10.0},
	}

	mockRepo.On("Create", ctx, mock.AnythingOfType("*domain.Order")).Return(errors.New("database error"))

	order, err := usecase.CreateOrder(ctx, userID, items)

	assert.Error(t, err)
	assert.Nil(t, order)
	assert.Contains(t, err.Error(), "failed to create order")
	mockRepo.AssertExpectations(t)
}

func TestGetOrder_Success(t *testing.T) {
	mockRepo := new(MockOrderRepository)
	usecase := NewOrderUsecase(mockRepo, nil)

	ctx := context.Background()
	orderID := "order123"

	expectedOrder := &domain.Order{
		ID:     orderID,
		UserID: "user123",
		Total:  100.0,
		Status: domain.OrderStatusPending,
	}

	mockRepo.On("GetByID", ctx, orderID).Return(expectedOrder, nil)

	order, err := usecase.GetOrder(ctx, orderID)

	assert.NoError(t, err)
	assert.NotNil(t, order)
	assert.Equal(t, expectedOrder.ID, order.ID)
	mockRepo.AssertExpectations(t)
}

func TestGetOrder_NotFound(t *testing.T) {
	mockRepo := new(MockOrderRepository)
	usecase := NewOrderUsecase(mockRepo, nil)

	ctx := context.Background()
	orderID := "nonexistent"

	mockRepo.On("GetByID", ctx, orderID).Return(nil, errors.New("order not found"))

	order, err := usecase.GetOrder(ctx, orderID)

	assert.Error(t, err)
	assert.Nil(t, order)
	mockRepo.AssertExpectations(t)
}

func TestGetUserOrders_Success(t *testing.T) {
	mockRepo := new(MockOrderRepository)
	usecase := NewOrderUsecase(mockRepo, nil)

	ctx := context.Background()
	userID := "user123"

	expectedOrders := []*domain.Order{
		{ID: "order1", UserID: userID, Total: 50.0},
		{ID: "order2", UserID: userID, Total: 75.0},
	}

	mockRepo.On("GetByUserID", ctx, userID).Return(expectedOrders, nil)

	orders, err := usecase.GetUserOrders(ctx, userID)

	assert.NoError(t, err)
	assert.NotNil(t, orders)
	assert.Len(t, orders, 2)
	mockRepo.AssertExpectations(t)
}

func TestUpdateOrderStatus_Success(t *testing.T) {
	mockRepo := new(MockOrderRepository)
	usecase := NewOrderUsecase(mockRepo, nil)

	ctx := context.Background()
	orderID := "order123"
	newStatus := domain.OrderStatusConfirmed

	mockRepo.On("UpdateStatus", ctx, orderID, newStatus).Return(nil)

	err := usecase.UpdateOrderStatus(ctx, orderID, newStatus)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestUpdateOrderStatus_InvalidStatus(t *testing.T) {
	mockRepo := new(MockOrderRepository)
	usecase := NewOrderUsecase(mockRepo, nil)

	ctx := context.Background()
	orderID := "order123"
	invalidStatus := domain.OrderStatus("invalid")

	err := usecase.UpdateOrderStatus(ctx, orderID, invalidStatus)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid order status")
	mockRepo.AssertNotCalled(t, "UpdateStatus")
}

func TestUpdateOrderStatus_RepositoryError(t *testing.T) {
	mockRepo := new(MockOrderRepository)
	usecase := NewOrderUsecase(mockRepo, nil)

	ctx := context.Background()
	orderID := "order123"
	newStatus := domain.OrderStatusShipped

	mockRepo.On("UpdateStatus", ctx, orderID, newStatus).Return(errors.New("update failed"))

	err := usecase.UpdateOrderStatus(ctx, orderID, newStatus)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to update order status")
	mockRepo.AssertExpectations(t)
}

func TestCancelOrder_Success(t *testing.T) {
	mockRepo := new(MockOrderRepository)
	usecase := NewOrderUsecase(mockRepo, nil)

	ctx := context.Background()
	orderID := "order123"

	mockRepo.On("UpdateStatus", ctx, orderID, domain.OrderStatusCancelled).Return(nil)

	err := usecase.CancelOrder(ctx, orderID)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}
