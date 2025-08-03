package controllers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"shopping-cart/config"
	"shopping-cart/models"
)

func CreateOrder(c *gin.Context) {
	username, _ := c.Get("username")
	var user models.User
	config.DB.Where("username = ?", username).First(&user)

	var cart models.Cart
	config.DB.Preload("Items").Where("user_id = ?", user.ID).First(&cart)

	order := models.Order{UserID: user.ID, Items: cart.Items}
	config.DB.Create(&order)

	config.DB.Model(&cart).Association("Items").Clear()

	c.JSON(http.StatusOK, gin.H{"message": "Order placed"})
}

func ListOrders(c *gin.Context) {
	var orders []models.Order
	config.DB.Preload("Items").Find(&orders)
	c.JSON(http.StatusOK, orders)
}
