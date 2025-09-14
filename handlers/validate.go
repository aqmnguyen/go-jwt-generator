package handlers

import (
	"encoding/json"
	"go-jwt-generator/types"
	"go-jwt-generator/utils"
	"net/http"
	"os"
)

func Validate(w http.ResponseWriter, r *http.Request) {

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

	token, err := utils.ParseToken(body.Token, jwtSecret)

	response := types.TokenValidateResponse{
		Valid: err == nil && token.Valid,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
