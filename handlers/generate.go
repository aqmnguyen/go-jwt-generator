package handlers

import (
	"encoding/json"
	"go-jwt-generator/types"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func Generate(w http.ResponseWriter, r *http.Request) {

	body := types.TokenBody{}
	err := json.NewDecoder(r.Body).Decode(&body)

	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	body.IAT = time.Now().Unix()
	body.EXP = time.Now().Add(time.Hour).Unix()

	log.Println(body)

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  body.Subject,
		"name": body.Name,
		"iat":  body.IAT,
		"exp":  body.EXP,
	})

	jwtSecret := os.Getenv("JWT_SECRET")

	if jwtSecret == "" {
		http.Error(w, "JWT_SECRET is not set", http.StatusInternalServerError)
		return
	}

	tokenString, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	log.Println(tokenString)

	response := types.TokenResponse{
		Token: tokenString,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)

}
