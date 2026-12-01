package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"hospital-middleware/internal/config"
	"hospital-middleware/internal/models"
	"hospital-middleware/internal/routes"
	"hospital-middleware/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func seedTestData() {
    _ = services.CreateStaff("admin", "123456", "HospitalA")
    _ = services.CreateStaff("staffB", "123456", "HospitalB")

    var existing models.Patient
    err := config.DB.
        Where("national_id = ? AND hospital = ?", "1234567890123", "HospitalA").
        First(&existing).Error

    if err != nil {
        config.DB.Create(&models.Patient{
            NationalID:  "1234567890123",
            FirstNameTH: "ชวัลลักษณ์",
            LastNameTH:  "เกษตรสิน",
            Hospital:    "HospitalA",
            PatientHN:   "HN001",
            DateOfBirth: "2004-05-03",
            PhoneNumber: "0924983889",
            Email:       "test@test.com",
            Gender:      "F",
        })
    }
}

func setupRouter() *gin.Engine {

	config.ConnectDatabase()

	config.DB.AutoMigrate(
		&models.Staff{},
		&models.Patient{},
	)

	seedTestData()

	gin.SetMode(gin.TestMode)

	router := gin.Default()

	routes.SetupRoutes(router)

	return router
}

func TestCreateStaff(t *testing.T) {

	router := setupRouter()

	username := fmt.Sprintf(
		"teststaff_%d",
		time.Now().UnixNano(),
	)

	body := fmt.Sprintf(`
	{
			"username":"%s",
			"password":"123456",
			"hospital":"HospitalA"
	}
	`, username)

	req, _ := http.NewRequest(
		"POST",
		"/staff/create",
		bytes.NewBuffer([]byte(body)),
	)

	req.Header.Set(
		"Content-Type",
		"application/json",
	)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(
		t,
		http.StatusCreated,
		w.Code,
	)

}

func TestLoginSuccess(t *testing.T) {

	router := setupRouter()

	body := `
	{
		"username":"admin",
		"password":"123456",
		"hospital":"HospitalA"
	}
	`

	req, _ := http.NewRequest(
		"POST",
		"/staff/login",
		bytes.NewBuffer([]byte(body)),
	)

	req.Header.Set(
		"Content-Type",
		"application/json",
	)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(
		t,
		http.StatusOK,
		w.Code,
	)

	var response map[string]string

	json.Unmarshal(
		w.Body.Bytes(),
		&response,
	)

	assert.NotEmpty(
		t,
		response["token"],
	)

}

func TestSearchPatientWithoutToken(t *testing.T) {

	router := setupRouter()

	req, _ := http.NewRequest(
		"POST",
		"/patient/search",
		bytes.NewBuffer([]byte(`{}`)),
	)

	req.Header.Set(
		"Content-Type",
		"application/json",
	)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(
		t,
		http.StatusUnauthorized,
		w.Code,
	)

}

func TestLoginWrongPassword(t *testing.T) {

	router := setupRouter()

	body := `
    {
        "username":"admin",
        "password":"wrongpassword",
        "hospital":"HospitalA"
    }
    `

	req, _ := http.NewRequest(
		"POST",
		"/staff/login",
		bytes.NewBuffer([]byte(body)),
	)

	req.Header.Set(
		"Content-Type",
		"application/json",
	)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(
		t,
		http.StatusUnauthorized,
		w.Code,
	)

}

func TestSearchPatientByNationalID(t *testing.T) {

	router := setupRouter()

	body := `
    {
        "username":"admin",
        "password":"123456",
        "hospital":"HospitalA"
    }
    `

	loginReq, _ := http.NewRequest(
		"POST",
		"/staff/login",
		bytes.NewBuffer([]byte(body)),
	)

	loginReq.Header.Set(
		"Content-Type",
		"application/json",
	)

	loginW := httptest.NewRecorder()

	router.ServeHTTP(loginW, loginReq)

	var loginResponse map[string]string

	json.Unmarshal(
		loginW.Body.Bytes(),
		&loginResponse,
	)

	token := loginResponse["token"]

	searchBody := `
    {
        "national_id":"1234567890123"
    }
    `

	req, _ := http.NewRequest(
		"POST",
		"/patient/search",
		bytes.NewBuffer([]byte(searchBody)),
	)

	req.Header.Set(
		"Authorization",
		"Bearer "+token,
	)

	req.Header.Set(
		"Content-Type",
		"application/json",
	)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(
        t,
        http.StatusOK,
        w.Code,
	)

	var patients []models.Patient

	err := json.Unmarshal(
			w.Body.Bytes(),
			&patients,
	)

	assert.NoError(
			t,
			err,
	)

	assert.Len(
			t,
			patients,
			1,
	)

	assert.Equal(
			t,
			"1234567890123",
			patients[0].NationalID,
	)

	assert.Equal(
			t,
			"HospitalA",
			patients[0].Hospital,
	)

}

func TestSearchPatientInvalidToken(t *testing.T) {

	router := setupRouter()

	req, _ := http.NewRequest(
		"POST",
		"/patient/search",
		bytes.NewBuffer([]byte(`{
            "national_id":"1234567890123"
        }`)),
	)

	req.Header.Set(
		"Authorization",
		"Bearer invalidtoken",
	)

	req.Header.Set(
		"Content-Type",
		"application/json",
	)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(
		t,
		http.StatusUnauthorized,
		w.Code,
	)

}

func TestSearchPatientWrongHospital(t *testing.T) {

	router := setupRouter()

	body := `
    {
        "username":"staffB",
        "password":"123456",
        "hospital":"HospitalB"
    }
    `

	loginReq, _ := http.NewRequest(
		"POST",
		"/staff/login",
		bytes.NewBuffer([]byte(body)),
	)

	loginReq.Header.Set(
		"Content-Type",
		"application/json",
	)

	loginW := httptest.NewRecorder()

	router.ServeHTTP(loginW, loginReq)

	var response map[string]string

	json.Unmarshal(
		loginW.Body.Bytes(),
		&response,
	)

	token := response["token"]

	req, _ := http.NewRequest(
		"POST",
		"/patient/search",
		bytes.NewBuffer([]byte(`
        {
            "national_id":"1234567890123"
        }
        `)),
	)

	req.Header.Set(
		"Authorization",
		"Bearer "+token,
	)

	req.Header.Set(
		"Content-Type",
		"application/json",
	)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(
		t,
		http.StatusOK,
		w.Code,
	)

	assert.Equal(
		t,
		"[]",
		w.Body.String(),
	)

}
