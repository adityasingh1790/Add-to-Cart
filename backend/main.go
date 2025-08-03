package main

import (
	"github.com/gin-gonic/gin"
	"shopping-cart/config"
	"shopping-cart/routes"
)

func main() {
	r := gin.Default()
	config.ConnectDatabase()
	routes.RegisterRoutes(r)
	r.Run(":8080")
}
