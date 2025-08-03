package controllers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"shopping-cart/config"
	"shopping-cart/models"
	"shopping-cart/utils"
)

func CreateUser(c *gin.Context) {
	var user models.User
	c.BindJSON(&user)
	config.DB.Create(&user)
	c.JSON(http.StatusCreated, user)
}

func Login(c *gin.Context) {
	var input models.User
	c.BindJSON(&input)
	var user models.User
	if err := config.DB.Where("username = ? AND password = ?", input.Username, input.Password).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid login"})
		return
	}
	token, _ := utils.GenerateToken(user.Username)
	user.Token = token
	config.DB.Save(&user)
	c.JSON(http.StatusOK, gin.H{"token": token})
}

func ListUsers(c *gin.Context) {
	var users []models.User
	config.DB.Find(&users)
	c.JSON(http.StatusOK, users)
}
