package services

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSearchHospitalA_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/patient/search/1234567890123", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"first_name_th": "สมชาย",
			"last_name_th":  "ใจดี",
			"first_name_en": "Somchai",
			"last_name_en":  "Jaidee",
			"date_of_birth": "1990-01-15",
			"patient_hn":    "HN999",
			"national_id":   "1234567890123",
			"gender":        "M",
		})
	}))
	defer srv.Close()

	t.Setenv("HOSPITAL_A_URL", srv.URL)

	patient, err := SearchHospitalA("1234567890123")

	require.NoError(t, err)
	assert.Equal(t, "Somchai", patient.FirstNameEN)
	assert.Equal(t, "HN999", patient.PatientHN)
	assert.Equal(t, "HospitalA", patient.Hospital)
}

func TestSearchHospitalA_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	t.Setenv("HOSPITAL_A_URL", srv.URL)

	_, err := SearchHospitalA("0000000000000")

	assert.Error(t, err)
}

func TestSearchHospitalA_UpstreamError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	t.Setenv("HOSPITAL_A_URL", srv.URL)

	_, err := SearchHospitalA("1234567890123")

	assert.Error(t, err)
}

func TestSearchHospitalA_MalformedJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("not-json"))
	}))
	defer srv.Close()

	t.Setenv("HOSPITAL_A_URL", srv.URL)

	_, err := SearchHospitalA("1234567890123")

	assert.Error(t, err)
}
