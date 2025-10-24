package events

import (
	"time"

	"github.com/wayar/golang-monorepo-multiservice-starter/services/order-service/domain"
)

// OrderEvent represents an order-related event
type OrderEvent struct {
	EventID   string             `json:"event_id"`
	EventType string             `json:"event_type"`
	OrderID   string             `json:"order_id"`
	UserID    string             `json:"user_id"`
	Status    domain.OrderStatus `json:"status,omitempty"`
	Total     float64            `json:"total,omitempty"`
	Timestamp time.Time          `json:"timestamp"`
}

// Event types
const (
	EventTypeOrderCreated       = "order.created"
	EventTypeOrderConfirmed     = "order.confirmed"
	EventTypeOrderShipped       = "order.shipped"
	EventTypeOrderDelivered     = "order.delivered"
	EventTypeOrderCancelled     = "order.cancelled"
	EventTypeOrderStatusUpdated = "order.status.updated"
)

// OrderEventBuilder builds order events
type OrderEventBuilder struct{}

// NewOrderEventBuilder creates a new event builder
func NewOrderEventBuilder() *OrderEventBuilder {
	return &OrderEventBuilder{}
}

// BuildOrderCreatedEvent creates an order created event
func (b *OrderEventBuilder) BuildOrderCreatedEvent(order *domain.Order) *OrderEvent {
	return &OrderEvent{
		EventID:   generateEventID(),
		EventType: EventTypeOrderCreated,
		OrderID:   order.ID,
		UserID:    order.UserID,
		Status:    order.Status,
		Total:     order.Total,
		Timestamp: time.Now(),
	}
}

// BuildOrderStatusUpdatedEvent creates an order status updated event
func (b *OrderEventBuilder) BuildOrderStatusUpdatedEvent(orderID, userID string, status domain.OrderStatus) *OrderEvent {
	return &OrderEvent{
		EventID:   generateEventID(),
		EventType: EventTypeOrderStatusUpdated,
		OrderID:   orderID,
		UserID:    userID,
		Status:    status,
		Timestamp: time.Now(),
	}
}

// BuildOrderCancelledEvent creates an order cancelled event
func (b *OrderEventBuilder) BuildOrderCancelledEvent(orderID, userID string) *OrderEvent {
	return &OrderEvent{
		EventID:   generateEventID(),
		EventType: EventTypeOrderCancelled,
		OrderID:   orderID,
		UserID:    userID,
		Status:    domain.OrderStatusCancelled,
		Timestamp: time.Now(),
	}
}

// generateEventID generates a unique event ID
func generateEventID() string {
	// Simple implementation - in production use UUID
	return time.Now().Format("20060102150405") + "-evt"
}
