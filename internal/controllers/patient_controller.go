package controllers

import (
	"net/http"

	"hospital-middleware/internal/models"
	"hospital-middleware/internal/services"

	"github.com/gin-gonic/gin"
)

func SearchPatient(c *gin.Context) {

	var req models.PatientSearchRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return

	}

	hospital := c.GetString("hospital")

	patients, err := services.SearchPatient(req, hospital)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return

	}

	c.JSON(http.StatusOK, patients)

}
