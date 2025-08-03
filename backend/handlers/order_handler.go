package handlers

import (
	"net/http"

	"shopping-cart-backend/database"
	"shopping-cart-backend/models"

	"github.com/gin-gonic/gin"
)

// CreateOrder converts a cart to an order
func CreateOrder(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	var req models.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get the cart
	var cart models.Cart
	if database.DB.Where("id = ? AND user_id = ?", req.CartID, userID).Preload("CartItems.Item").First(&cart).RecordNotFound() {
		c.JSON(http.StatusNotFound, gin.H{"error": "Cart not found"})
		return
	}

	// Check if cart has items
	if len(cart.CartItems) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cart is empty"})
		return
	}

	// Calculate total amount
	var totalAmount float64
	for _, cartItem := range cart.CartItems {
		totalAmount += cartItem.Item.Price * float64(cartItem.Quantity)
	}

	// Create order
	order := models.Order{
		UserID:      userID,
		TotalAmount: totalAmount,
		Status:      "pending",
	}

	if err := database.DB.Create(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order"})
		return
	}

	// Create order items
	for _, cartItem := range cart.CartItems {
		orderItem := models.OrderItem{
			OrderID:  order.ID,
			ItemID:   cartItem.ItemID,
			Quantity: cartItem.Quantity,
			Price:    cartItem.Item.Price,
		}
		if err := database.DB.Create(&orderItem).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order item"})
			return
		}
	}

	// Clear the cart
	if err := database.DB.Delete(&cart.CartItems).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to clear cart"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Order created successfully",
		"order": gin.H{
			"id":           order.ID,
			"total_amount": order.TotalAmount,
			"status":       order.Status,
		},
	})
}

// GetOrders lists all orders (admin function)
func GetOrders(c *gin.Context) {
	var orders []models.Order
	if err := database.DB.Preload("User").Preload("OrderItems.Item").Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch orders"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"orders": orders})
}

// GetUserOrders gets the current user's orders
func GetUserOrders(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	var orders []models.Order
	if err := database.DB.Where("user_id = ?", userID).Preload("OrderItems.Item").Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user orders"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"orders": orders})
}
