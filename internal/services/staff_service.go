package services

import (
	"errors"

	"hospital-middleware/internal/models"
	"hospital-middleware/internal/repository"
	"hospital-middleware/internal/utils"
)

var ErrInvalidCredentials = errors.New("invalid username, password, or hospital")

func CreateStaff(username, password, hospital string) error {

	existing, _ := repository.GetStaffByUsername(username)

	if existing != nil {
		return errors.New("username already exists")
	}

	hash, err := utils.HashPassword(password)

	if err != nil {
		return err
	}

	staff := models.Staff{
		Username: username,
		Password: hash,
		Hospital: hospital,
	}

	return repository.CreateStaff(&staff)
}

func Login(username, password, hospital string) (string, error) {

	staff, err := repository.GetStaffByUsername(username)

	if err != nil {
		return "", ErrInvalidCredentials
	}

	if !utils.CheckPassword(password, staff.Password) {
		return "", ErrInvalidCredentials
	}

	if staff.Hospital != hospital {
		return "", ErrInvalidCredentials
	}

	return utils.GenerateToken(staff.Username, staff.Hospital)
}
