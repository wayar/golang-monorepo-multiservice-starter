package validator

import (
	"fmt"

	"github.com/wayar/golang-monorepo-multiservice-starter/services/order-service/domain"
)

// OrderValidator provides validation for order-related operations
type OrderValidator struct{}

// NewOrderValidator creates a new order validator
func NewOrderValidator() *OrderValidator {
	return &OrderValidator{}
}

// ValidateOrderItems validates order items
func (v *OrderValidator) ValidateOrderItems(items []domain.OrderItem) error {
	if len(items) == 0 {
		return fmt.Errorf("order must contain at least one item")
	}

	if len(items) > 100 {
		return fmt.Errorf("order cannot contain more than 100 items")
	}

	for i, item := range items {
		if err := v.ValidateOrderItem(item); err != nil {
			return fmt.Errorf("item %d: %w", i+1, err)
		}
	}

	return nil
}

// ValidateOrderItem validates a single order item
func (v *OrderValidator) ValidateOrderItem(item domain.OrderItem) error {
	if item.ProductID == "" {
		return fmt.Errorf("product ID is required")
	}

	if item.Name == "" {
		return fmt.Errorf("product name is required")
	}

	if item.Quantity <= 0 {
		return fmt.Errorf("quantity must be greater than 0")
	}

	if item.Quantity > 1000 {
		return fmt.Errorf("quantity cannot exceed 1000")
	}

	if item.Price < 0 {
		return fmt.Errorf("price cannot be negative")
	}

	if item.Price > 1000000 {
		return fmt.Errorf("price exceeds maximum allowed value")
	}

	return nil
}

// ValidateOrderStatus validates order status
func (v *OrderValidator) ValidateOrderStatus(status domain.OrderStatus) error {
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

	return nil
}

// ValidateOrderID validates order ID format
func (v *OrderValidator) ValidateOrderID(id string) error {
	if id == "" {
		return fmt.Errorf("order ID is required")
	}

	if len(id) < 32 {
		return fmt.Errorf("invalid order ID format")
	}

	return nil
}

// ValidateUserID validates user ID format
func (v *OrderValidator) ValidateUserID(userID string) error {
	if userID == "" {
		return fmt.Errorf("user ID is required")
	}

	if len(userID) < 3 {
		return fmt.Errorf("invalid user ID format")
	}

	return nil
}
