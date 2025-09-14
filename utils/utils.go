package utils

import (
	"github.com/golang-jwt/jwt/v5"
)

func ParseToken(jwtToken string, jwtSecret string) (token *jwt.Token, err error) {
	token, err = jwt.Parse(jwtToken, func(token *jwt.Token) (interface{}, error) {
		return []byte(jwtSecret), nil
	})

	return token, err
}
