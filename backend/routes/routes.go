package routes

import (
	"shopping-cart-backend/handlers"
	"shopping-cart-backend/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all the routes for the application
func SetupRoutes(r *gin.Engine) {
	// Enable CORS
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// API routes
	api := r.Group("/api")
	{
		// User routes
		users := api.Group("/users")
		{
			users.POST("/", handlers.CreateUser)
			users.GET("/", handlers.GetUsers)
			users.POST("/login", handlers.LoginUser)
		}

		// Item routes
		items := api.Group("/items")
		{
			items.POST("/", handlers.CreateItem)
			items.GET("/", handlers.GetItems)
		}

		// Cart routes (require authentication)
		carts := api.Group("/carts")
		carts.Use(middleware.AuthMiddleware())
		{
			carts.POST("/", handlers.AddToCart)
			carts.GET("/", handlers.GetCarts)
			carts.GET("/user", handlers.GetUserCart)
		}

		// Order routes (require authentication)
		orders := api.Group("/orders")
		orders.Use(middleware.AuthMiddleware())
		{
			orders.POST("/", handlers.CreateOrder)
			orders.GET("/", handlers.GetOrders)
			orders.GET("/user", handlers.GetUserOrders)
		}
	}

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
}
