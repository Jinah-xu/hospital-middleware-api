package services

import (
	"hospital-middleware/internal/models"
	"hospital-middleware/internal/repository"
)

func SearchPatient(req models.PatientSearchRequest, hospital string) ([]models.Patient, error) {

	patients, err := repository.SearchPatient(req, hospital)

	if err != nil {
		return nil, err
	}

	// found in database

	if len(patients) > 0 {

		return patients, nil

	}

	// not found -> call Hospital A

	if req.NationalID != "" {

		patient, err := SearchHospitalA(req.NationalID)

		if err != nil {
			return []models.Patient{}, nil
		}

		if !repository.PatientExists(patient) {
    		repository.CreatePatient(patient)
		}

		return []models.Patient{*patient}, nil
	}

	if req.PassportID != "" {

		patient, err := SearchHospitalA(req.PassportID)

		if err != nil {
			return []models.Patient{}, nil
		}

		if !repository.PatientExists(patient) {
			repository.CreatePatient(patient)
		}

		return []models.Patient{*patient}, nil
	}

	return []models.Patient{}, nil

}
