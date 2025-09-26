package handlers

import (
	"encoding/json"
	"go-jwt-generator/types"
	"go-jwt-generator/utils"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func Generate(w http.ResponseWriter, r *http.Request) {

	body := types.TokenBody{}
	err := json.NewDecoder(r.Body).Decode(&body)

	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}

	body.IAT = time.Now().Unix()
	body.EXP = time.Now().Add(time.Hour).Unix()

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  body.Subject,
		"name": body.Name,
		"iat":  body.IAT,
		"exp":  body.EXP,
	})

	jwtSecret, err := utils.GetSecret()
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "MISSING_SECRET", err.Error())
		return
	}

	tokenString, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "TOKEN_SIGNING_ERROR", err.Error())
		return
	}

	response := types.TokenResponse{
		Token: tokenString,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)

}
