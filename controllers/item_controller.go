package controllers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"shopping-cart/config"
	"shopping-cart/models"
)

func CreateItem(c *gin.Context) {
	var item models.Item
	c.BindJSON(&item)
	config.DB.Create(&item)
	c.JSON(http.StatusCreated, item)
}

func ListItems(c *gin.Context) {
	var items []models.Item
	config.DB.Find(&items)
	c.JSON(http.StatusOK, items)
}
