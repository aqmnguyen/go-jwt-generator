package handlers

import (
	"encoding/json"
	"go-jwt-generator/types"
	"go-jwt-generator/utils"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
)

func Parse(w http.ResponseWriter, r *http.Request) {

	body := types.TokenResponse{}
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	jwtSecret, err := utils.GetSecret()
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "MISSING_SECRET", err.Error())
		return
	}

	token, err := utils.ParseToken(body.Token, jwtSecret)

	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "TOKEN_PARSING_ERROR", err.Error())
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
