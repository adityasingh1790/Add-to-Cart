package controllers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"shopping-cart/config"
	"shopping-cart/models"
)

func AddToCart(c *gin.Context) {
	username, _ := c.Get("username")
	var user models.User
	config.DB.Where("username = ?", username).First(&user)

	var input struct {
		ItemIDs []uint `json:"item_ids"`
	}
	c.BindJSON(&input)

	var items []models.Item
	config.DB.Where("id IN (?)", input.ItemIDs).Find(&items)

	var cart models.Cart
	if err := config.DB.Where("user_id = ?", user.ID).First(&cart).Error; err != nil {
		cart = models.Cart{UserID: user.ID}
		config.DB.Create(&cart)
	}
	config.DB.Model(&cart).Association("Items").Append(items)
	c.JSON(http.StatusOK, gin.H{"message": "Added to cart"})
}

func ListCarts(c *gin.Context) {
	var carts []models.Cart
	config.DB.Preload("Items").Find(&carts)
	c.JSON(http.StatusOK, carts)
}
