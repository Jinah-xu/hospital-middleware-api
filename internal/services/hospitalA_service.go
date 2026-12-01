package services

import (
	"encoding/json"
	"fmt"
	"net/http"

	"hospital-middleware/internal/config"
	"hospital-middleware/internal/models"
)

func SearchHospitalA(id string) (*models.Patient, error) {

	url := fmt.Sprintf(
		"%s/patient/search/%s",
		config.GetHospitalAURL(),
		id,
	)

	resp, err := http.Get(url)

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("hospital A returned status %d", resp.StatusCode)
	}

	var patient models.Patient

	err = json.NewDecoder(resp.Body).Decode(&patient)

	if err != nil {
		return nil, err
	}

	patient.Hospital = "HospitalA"

	return &patient, nil
}
