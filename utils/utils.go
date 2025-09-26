package utils

import (
	"encoding/json"
	"errors"
	"go-jwt-generator/types"
	"net/http"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(jwtSecret string, method jwt.SigningMethod, claims jwt.MapClaims) (tokenString string, err error) {

	token := jwt.NewWithClaims(method, claims)
	tokenString, err = token.SignedString([]byte(jwtSecret))
	if err != nil {
		return "", err
	}

	return tokenString, err
}

func ParseToken(jwtToken string, jwtSecret string) (token *jwt.Token, err error) {
	token, err = jwt.Parse(jwtToken, func(token *jwt.Token) (interface{}, error) {
		return []byte(jwtSecret), nil
	})

	return token, err
}

func GetSecret() (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return "", errors.New("JWT_SECRET is not set")
	}
	return secret, nil
}

func WriteError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(types.ErrorResponse{
		Error: types.APIError{
			Code:    code,
			Message: message,
			Status:  status,
		},
	})
}
