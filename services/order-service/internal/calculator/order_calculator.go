package calculator

import (
	"math"

	"github.com/wayar/golang-monorepo-multiservice-starter/services/order-service/domain"
)

// OrderCalculator handles order-related calculations
type OrderCalculator struct {
	taxRate      float64
	shippingRate float64
}

// NewOrderCalculator creates a new order calculator
func NewOrderCalculator() *OrderCalculator {
	return &OrderCalculator{
		taxRate:      0.10, // 10% tax
		shippingRate: 5.00, // $5 flat shipping
	}
}

// CalculateSubtotal calculates the subtotal from order items
func (c *OrderCalculator) CalculateSubtotal(items []domain.OrderItem) float64 {
	var subtotal float64
	for _, item := range items {
		subtotal += item.Price * float64(item.Quantity)
	}
	return c.roundToTwoDecimals(subtotal)
}

// CalculateTax calculates tax on the subtotal
func (c *OrderCalculator) CalculateTax(subtotal float64) float64 {
	return c.roundToTwoDecimals(subtotal * c.taxRate)
}

// CalculateShipping calculates shipping cost
func (c *OrderCalculator) CalculateShipping(items []domain.OrderItem) float64 {
	// Free shipping for orders over $100
	subtotal := c.CalculateSubtotal(items)
	if subtotal >= 100.00 {
		return 0.00
	}
	return c.shippingRate
}

// CalculateTotal calculates the total order amount
func (c *OrderCalculator) CalculateTotal(items []domain.OrderItem) float64 {
	subtotal := c.CalculateSubtotal(items)
	tax := c.CalculateTax(subtotal)
	shipping := c.CalculateShipping(items)
	
	total := subtotal + tax + shipping
	return c.roundToTwoDecimals(total)
}

// CalculateDiscount calculates discount based on item count
func (c *OrderCalculator) CalculateDiscount(items []domain.OrderItem) float64 {
	itemCount := len(items)
	
	// 5% discount for 5+ items
	if itemCount >= 5 {
		subtotal := c.CalculateSubtotal(items)
		return c.roundToTwoDecimals(subtotal * 0.05)
	}
	
	// 10% discount for 10+ items
	if itemCount >= 10 {
		subtotal := c.CalculateSubtotal(items)
		return c.roundToTwoDecimals(subtotal * 0.10)
	}
	
	return 0.00
}

// roundToTwoDecimals rounds a float to 2 decimal places
func (c *OrderCalculator) roundToTwoDecimals(value float64) float64 {
	return math.Round(value*100) / 100
}

// GetItemCount returns total quantity of items
func (c *OrderCalculator) GetItemCount(items []domain.OrderItem) int {
	count := 0
	for _, item := range items {
		count += item.Quantity
	}
	return count
}
