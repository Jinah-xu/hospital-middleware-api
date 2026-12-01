package routes

import (
	"hospital-middleware/internal/controllers"
	"hospital-middleware/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {

	router.POST("/staff/create", controllers.CreateStaff)

	router.POST("/staff/login", controllers.Login)

	protected := router.Group("/")
	protected.Use(middleware.AuthMiddleware())

	protected.POST("/patient/search", controllers.SearchPatient)

}
