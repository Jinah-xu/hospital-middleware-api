package repository

import (
	"hospital-middleware/internal/config"
	"hospital-middleware/internal/models"
)

func SearchPatient(req models.PatientSearchRequest, hospital string) ([]models.Patient, error) {

	db := config.DB.Model(&models.Patient{})

	db = db.Where("hospital = ?", hospital)

	if req.NationalID != "" {
		db = db.Where("national_id = ?", req.NationalID)
	}

	if req.PassportID != "" {
		db = db.Where("passport_id = ?", req.PassportID)
	}

	if req.FirstName != "" {
		db = db.Where(
			"first_name_th ILIKE ? OR first_name_en ILIKE ?",
			"%"+req.FirstName+"%",
			"%"+req.FirstName+"%",
		)
	}

	if req.MiddleName != "" {
		db = db.Where(
			"middle_name_th ILIKE ? OR middle_name_en ILIKE ?",
			"%"+req.MiddleName+"%",
			"%"+req.MiddleName+"%",
		)
	}

	if req.LastName != "" {
		db = db.Where(
			"last_name_th ILIKE ? OR last_name_en ILIKE ?",
			"%"+req.LastName+"%",
			"%"+req.LastName+"%",
		)
	}

	if req.DateOfBirth != "" {
		db = db.Where("date_of_birth = ?", req.DateOfBirth)
	}

	if req.PhoneNumber != "" {
		db = db.Where("phone_number = ?", req.PhoneNumber)
	}

	if req.Email != "" {
		db = db.Where("email = ?", req.Email)
	}

	var patients []models.Patient

	err := db.Find(&patients).Error

	return patients, err
}

func CreatePatient(patient *models.Patient) error {

	var existing models.Patient

	// check duplicate by national_id
	if patient.NationalID != "" {

		err := config.DB.
			Where("national_id = ?", patient.NationalID).
			First(&existing).Error

		if err == nil {
			return nil
		}
	}

	// check duplicate by passport_id
	if patient.PassportID != "" {

		err := config.DB.
			Where("passport_id = ?", patient.PassportID).
			First(&existing).Error

		if err == nil {
			return nil
		}
	}

	return config.DB.Create(patient).Error
}

func PatientExists(patient *models.Patient) bool {

    var count int64

    db := config.DB.Model(&models.Patient{})

    if patient.NationalID != "" {

        db.Where(
            "national_id = ? AND hospital = ?",
            patient.NationalID,
            patient.Hospital,
        )

    } else {

        db.Where(
            "passport_id = ? AND hospital = ?",
            patient.PassportID,
            patient.Hospital,
        )

    }

    db.Count(&count)

    return count > 0
}