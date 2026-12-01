package main

import (

	"hospital-middleware/internal/config"
	"hospital-middleware/internal/models"
	"hospital-middleware/internal/routes"

	"github.com/gin-gonic/gin"
)

func main() {

	gin.SetMode(gin.ReleaseMode)
	config.ConnectDatabase()


	config.DB.AutoMigrate(
		&models.Staff{},
		&models.Patient{},
	)

	router := gin.Default()

	routes.SetupRoutes(router)

	router.Run(":8080")
}

