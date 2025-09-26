package handlers

import (
	"encoding/json"
	"go-jwt-generator/types"
	"go-jwt-generator/utils"
	"net/http"
)

func Validate(w http.ResponseWriter, r *http.Request) {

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

	response := types.TokenValidateResponse{
		Valid: err == nil && token.Valid,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
