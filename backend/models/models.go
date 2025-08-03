package models

import (
	"time"
)

// User represents a user in the system
type User struct {
	ID        uint      `json:"id" gorm:"primary_key"`
	Username  string    `json:"username" gorm:"unique;not null"`
	Password  string    `json:"-" gorm:"not null"` // "-" means this field won't be included in JSON
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Orders    []Order   `json:"orders,omitempty"`
}

// Item represents a product/item in the store
type Item struct {
	ID          uint        `json:"id" gorm:"primary_key"`
	Name        string      `json:"name" gorm:"not null"`
	Description string      `json:"description"`
	Price       float64     `json:"price" gorm:"not null"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	CartItems   []CartItem  `json:"cart_items,omitempty"`
	OrderItems  []OrderItem `json:"order_items,omitempty"`
}

// Cart represents a user's shopping cart
type Cart struct {
	ID        uint       `json:"id" gorm:"primary_key"`
	UserID    uint       `json:"user_id" gorm:"not null;unique"`
	CartItems []CartItem `json:"cart_items,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// CartItem represents an item in a cart
type CartItem struct {
	ID       uint `json:"id" gorm:"primary_key"`
	CartID   uint `json:"cart_id" gorm:"not null"`
	ItemID   uint `json:"item_id" gorm:"not null"`
	Item     Item `json:"item,omitempty"`
	Quantity int  `json:"quantity" gorm:"default:1"`
}

// Order represents a completed order
type Order struct {
	ID          uint        `json:"id" gorm:"primary_key"`
	UserID      uint        `json:"user_id" gorm:"not null"`
	TotalAmount float64     `json:"total_amount" gorm:"not null"`
	Status      string      `json:"status" gorm:"default:'pending'"`
	OrderItems  []OrderItem `json:"order_items,omitempty"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

// OrderItem represents an item in an order
type OrderItem struct {
	ID       uint    `json:"id" gorm:"primary_key"`
	OrderID  uint    `json:"order_id" gorm:"not null"`
	ItemID   uint    `json:"item_id" gorm:"not null"`
	Item     Item    `json:"item,omitempty"`
	Quantity int     `json:"quantity" gorm:"not null"`
	Price    float64 `json:"price" gorm:"not null"`
}

// LoginRequest represents the login request structure
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// CreateUserRequest represents the user creation request structure
type CreateUserRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// CreateItemRequest represents the item creation request structure
type CreateItemRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"required"`
}

// AddToCartRequest represents the add to cart request structure
type AddToCartRequest struct {
	ItemID   uint `json:"item_id" binding:"required"`
	Quantity int  `json:"quantity" binding:"required"`
}

// CreateOrderRequest represents the order creation request structure
type CreateOrderRequest struct {
	CartID uint `json:"cart_id" binding:"required"`
}
