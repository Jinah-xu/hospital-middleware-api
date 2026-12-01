package utils

import (
	"time"

	"hospital-middleware/internal/config"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(username, hospital string) (string, error) {

	claims := jwt.MapClaims{
		"username": username,
		"hospital": hospital,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	return token.SignedString(
		[]byte(config.GetJWTSecret()),
	)
}

func ValidateToken(tokenString string) (*jwt.Token, error) {

	return jwt.Parse(
		tokenString,
		func(token *jwt.Token) (interface{}, error) {

			return []byte(config.GetJWTSecret()), nil

		},
	)
}