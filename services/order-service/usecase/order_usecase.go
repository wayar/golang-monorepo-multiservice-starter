package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/wayar/golang-monorepo-multiservice-starter/plugin/queue"
	"github.com/wayar/golang-monorepo-multiservice-starter/services/order-service/domain"
)

// OrderUsecase handles order business logic
type OrderUsecase struct {
	orderRepo   domain.OrderRepository
	queuePlugin queue.Plugin
}

// NewOrderUsecase creates a new OrderUsecase
func NewOrderUsecase(orderRepo domain.OrderRepository, queuePlugin queue.Plugin) *OrderUsecase {
	return &OrderUsecase{
		orderRepo:   orderRepo,
		queuePlugin: queuePlugin,
	}
}

// CreateOrder creates a new order
func (u *OrderUsecase) CreateOrder(ctx context.Context, userID string, items []domain.OrderItem) (*domain.Order, error) {
	// Calculate total
	var total float64
	for _, item := range items {
		total += item.Price * float64(item.Quantity)
	}

	order := &domain.Order{
		ID:        uuid.New().String(),
		UserID:    userID,
		Items:     items,
		Total:     total,
		Status:    domain.OrderStatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := u.orderRepo.Create(ctx, order); err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	// Publish order created event to RabbitMQ
	if u.queuePlugin != nil {
		orderJSON, _ := json.Marshal(order)
		_ = u.queuePlugin.Publish(ctx, "", "order.created", orderJSON)
	}

	return order, nil
}

// GetOrder retrieves an order by ID
func (u *OrderUsecase) GetOrder(ctx context.Context, id string) (*domain.Order, error) {
	order, err := u.orderRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	return order, nil
}

// GetUserOrders retrieves all orders for a user
func (u *OrderUsecase) GetUserOrders(ctx context.Context, userID string) ([]*domain.Order, error) {
	orders, err := u.orderRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user orders: %w", err)
	}
	return orders, nil
}

// UpdateOrderStatus updates the status of an order
func (u *OrderUsecase) UpdateOrderStatus(ctx context.Context, id string, status domain.OrderStatus) error {
	// Validate status
	validStatuses := map[domain.OrderStatus]bool{
		domain.OrderStatusPending:   true,
		domain.OrderStatusConfirmed: true,
		domain.OrderStatusShipped:   true,
		domain.OrderStatusDelivered: true,
		domain.OrderStatusCancelled: true,
	}

	if !validStatuses[status] {
		return fmt.Errorf("invalid order status: %s", status)
	}

	if err := u.orderRepo.UpdateStatus(ctx, id, status); err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}

	// Publish status update event
	if u.queuePlugin != nil {
		event := map[string]interface{}{
			"order_id": id,
			"status":   status,
			"updated_at": time.Now(),
		}
		eventJSON, _ := json.Marshal(event)
		_ = u.queuePlugin.Publish(ctx, "", "order.status.updated", eventJSON)
	}

	return nil
}

// CancelOrder cancels an order
func (u *OrderUsecase) CancelOrder(ctx context.Context, id string) error {
	return u.UpdateOrderStatus(ctx, id, domain.OrderStatusCancelled)
}
