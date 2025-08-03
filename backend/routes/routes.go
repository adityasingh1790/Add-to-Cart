package routes

import (
	"github.com/gin-gonic/gin"
	"shopping-cart/controllers"
	"shopping-cart/middleware"
)

func RegisterRoutes(r *gin.Engine) {
	r.POST("/users", controllers.CreateUser)
	r.POST("/users/login", controllers.Login)
	r.GET("/users", controllers.ListUsers)
	r.POST("/items", controllers.CreateItem)
	r.GET("/items", controllers.ListItems)

	auth := r.Group("/")
	auth.Use(middleware.AuthMiddleware())
	{
		auth.POST("/carts", controllers.AddToCart)
		auth.GET("/carts", controllers.ListCarts)
		auth.POST("/orders", controllers.CreateOrder)
		auth.GET("/orders", controllers.ListOrders)
	}
}
