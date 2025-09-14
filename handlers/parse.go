package handlers

import (
	"encoding/json"
	"go-jwt-generator/types"
	"net/http"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

func Parse(w http.ResponseWriter, r *http.Request) {

	body := types.TokenResponse{}
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		http.Error(w, "JWT_SECRET is not set", http.StatusInternalServerError)
		return
	}

	token, err := jwt.Parse(body.Token, func(token *jwt.Token) (interface{}, error) {
		return []byte(jwtSecret), nil
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	claims := token.Claims.(jwt.MapClaims)
	response := types.TokenBody{
		Subject: claims["sub"].(string),
		Name:    claims["name"].(string),
		IAT:     int64(claims["iat"].(float64)),
		EXP:     int64(claims["exp"].(float64)),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
