package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"shopping-cart-backend/database"
	"shopping-cart-backend/models"
)

// AddToCart handles adding items to a user's cart
func AddToCart(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	var req models.AddToCartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if item exists
	var item models.Item
	if database.DB.First(&item, req.ItemID).RecordNotFound() {
		c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
		return
	}

	// Get or create user's cart
	var cart models.Cart
	if database.DB.Where("user_id = ?", userID).First(&cart).RecordNotFound() {
		cart = models.Cart{UserID: userID}
		if err := database.DB.Create(&cart).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create cart"})
			return
		}
	}

	// Check if item already exists in cart
	var existingCartItem models.CartItem
	if !database.DB.Where("cart_id = ? AND item_id = ?", cart.ID, req.ItemID).First(&existingCartItem).RecordNotFound() {
		// Update quantity
		existingCartItem.Quantity += req.Quantity
		if err := database.DB.Save(&existingCartItem).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update cart item"})
			return
		}
	} else {
		// Create new cart item
		cartItem := models.CartItem{
			CartID:   cart.ID,
			ItemID:   req.ItemID,
			Quantity: req.Quantity,
		}
		if err := database.DB.Create(&cartItem).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add item to cart"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Item added to cart successfully",
		"cart_id": cart.ID,
	})
}

// GetCarts lists all carts (admin function)
func GetCarts(c *gin.Context) {
	var carts []models.Cart
	if err := database.DB.Preload("User").Preload("CartItems.Item").Find(&carts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch carts"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"carts": carts})
}

// GetUserCart gets the current user's cart
func GetUserCart(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	var cart models.Cart
	if database.DB.Where("user_id = ?", userID).Preload("CartItems.Item").First(&cart).RecordNotFound() {
		c.JSON(http.StatusNotFound, gin.H{"error": "Cart not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"cart": cart})
} 