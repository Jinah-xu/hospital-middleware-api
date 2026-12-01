package config

import "os"

func GetHospitalAURL() string {

	url := os.Getenv("HOSPITAL_A_URL")

	if url == "" {
		url = "https://hospital-a.api.co.th"
	}

	return url
}

func GetJWTSecret() string {

	secret := os.Getenv("JWT_SECRET")

	if secret == "" {
		secret = "mysecretkey"
	}

	return secret
}