package config

import (
	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/sqlite"
	"shopping-cart/models"
)

var DB *gorm.DB

func ConnectDatabase() {
	database, err := gorm.Open("sqlite3", "shopping.db")
	if err != nil {
		panic("Failed to connect to database!")
	}
	database.AutoMigrate(&models.User{}, &models.Item{}, &models.Cart{}, &models.Order{})
	DB = database
}
