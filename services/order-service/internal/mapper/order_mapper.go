package mapper

import (
	"github.com/wayar/golang-monorepo-multiservice-starter/services/order-service/domain"
)

// OrderDTO represents order data transfer object
type OrderDTO struct {
	ID        string              `json:"id"`
	UserID    string              `json:"user_id"`
	Items     []OrderItemDTO      `json:"items"`
	Total     float64             `json:"total"`
	Status    domain.OrderStatus  `json:"status"`
	CreatedAt string              `json:"created_at"`
	UpdatedAt string              `json:"updated_at"`
}

// OrderItemDTO represents order item data transfer object
type OrderItemDTO struct {
	ProductID string  `json:"product_id"`
	Name      string  `json:"name"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"`
	Subtotal  float64 `json:"subtotal"`
}

// OrderSummaryDTO represents a summarized order view
type OrderSummaryDTO struct {
	ID         string             `json:"id"`
	UserID     string             `json:"user_id"`
	ItemCount  int                `json:"item_count"`
	Total      float64            `json:"total"`
	Status     domain.OrderStatus `json:"status"`
	CreatedAt  string             `json:"created_at"`
}

// OrderMapper handles mapping between domain and DTO
type OrderMapper struct{}

// NewOrderMapper creates a new order mapper
func NewOrderMapper() *OrderMapper {
	return &OrderMapper{}
}

// ToDTO converts domain.Order to OrderDTO
func (m *OrderMapper) ToDTO(order *domain.Order) *OrderDTO {
	if order == nil {
		return nil
	}

	items := make([]OrderItemDTO, len(order.Items))
	for i, item := range order.Items {
		items[i] = OrderItemDTO{
			ProductID: item.ProductID,
			Name:      item.Name,
			Quantity:  item.Quantity,
			Price:     item.Price,
			Subtotal:  item.Price * float64(item.Quantity),
		}
	}

	return &OrderDTO{
		ID:        order.ID,
		UserID:    order.UserID,
		Items:     items,
		Total:     order.Total,
		Status:    order.Status,
		CreatedAt: order.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: order.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

// ToDTOList converts slice of domain.Order to slice of OrderDTO
func (m *OrderMapper) ToDTOList(orders []*domain.Order) []*OrderDTO {
	if orders == nil {
		return []*OrderDTO{}
	}

	dtos := make([]*OrderDTO, len(orders))
	for i, order := range orders {
		dtos[i] = m.ToDTO(order)
	}

	return dtos
}

// ToSummaryDTO converts domain.Order to OrderSummaryDTO
func (m *OrderMapper) ToSummaryDTO(order *domain.Order) *OrderSummaryDTO {
	if order == nil {
		return nil
	}

	return &OrderSummaryDTO{
		ID:        order.ID,
		UserID:    order.UserID,
		ItemCount: len(order.Items),
		Total:     order.Total,
		Status:    order.Status,
		CreatedAt: order.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

// ToSummaryDTOList converts slice of domain.Order to slice of OrderSummaryDTO
func (m *OrderMapper) ToSummaryDTOList(orders []*domain.Order) []*OrderSummaryDTO {
	if orders == nil {
		return []*OrderSummaryDTO{}
	}

	dtos := make([]*OrderSummaryDTO, len(orders))
	for i, order := range orders {
		dtos[i] = m.ToSummaryDTO(order)
	}

	return dtos
}
