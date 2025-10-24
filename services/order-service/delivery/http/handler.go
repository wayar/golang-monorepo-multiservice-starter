package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/wayar/golang-monorepo-multiservice-starter/lib/response"
	"github.com/wayar/golang-monorepo-multiservice-starter/services/order-service/domain"
	"github.com/wayar/golang-monorepo-multiservice-starter/services/order-service/usecase"
)

// OrderHandler handles HTTP requests for orders
type OrderHandler struct {
	orderUsecase *usecase.OrderUsecase
}

// NewOrderHandler creates a new order handler
func NewOrderHandler(orderUsecase *usecase.OrderUsecase) *OrderHandler {
	return &OrderHandler{
		orderUsecase: orderUsecase,
	}
}

type createOrderRequest struct {
	UserID string             `json:"user_id" binding:"required"`
	Items  []domain.OrderItem `json:"items" binding:"required,min=1"`
}

type updateStatusRequest struct {
	Status domain.OrderStatus `json:"status" binding:"required"`
}

// CreateOrder handles order creation
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req createOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.Error(err.Error(), "Invalid request"))
		return
	}

	order, err := h.orderUsecase.CreateOrder(c.Request.Context(), req.UserID, req.Items)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Error(err.Error(), "Failed to create order"))
		return
	}

	c.JSON(http.StatusCreated, response.Success(order, "Order created successfully"))
}

// GetOrder handles getting an order by ID
func (h *OrderHandler) GetOrder(c *gin.Context) {
	id := c.Param("id")

	order, err := h.orderUsecase.GetOrder(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, response.Error(err.Error(), "Order not found"))
		return
	}

	c.JSON(http.StatusOK, response.Success(order, "Order retrieved successfully"))
}

// GetUserOrders handles getting all orders for a user
func (h *OrderHandler) GetUserOrders(c *gin.Context) {
	userID := c.Param("userId")

	orders, err := h.orderUsecase.GetUserOrders(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Error(err.Error(), "Failed to retrieve orders"))
		return
	}

	c.JSON(http.StatusOK, response.Success(orders, "Orders retrieved successfully"))
}

// UpdateOrderStatus handles updating order status
func (h *OrderHandler) UpdateOrderStatus(c *gin.Context) {
	id := c.Param("id")

	var req updateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.Error(err.Error(), "Invalid request"))
		return
	}

	if err := h.orderUsecase.UpdateOrderStatus(c.Request.Context(), id, req.Status); err != nil {
		c.JSON(http.StatusInternalServerError, response.Error(err.Error(), "Failed to update order status"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil, "Order status updated successfully"))
}
