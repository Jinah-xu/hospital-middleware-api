package repository

import (
	"hospital-middleware/internal/config"
	"hospital-middleware/internal/models"
)

func CreateStaff(staff *models.Staff) error {
	return config.DB.Create(staff).Error
}

func GetStaffByUsername(username string) (*models.Staff, error) {

	var staff models.Staff

	err := config.DB.Where("username = ?", username).First(&staff).Error

	if err != nil {
		return nil, err
	}

	return &staff, nil
}
