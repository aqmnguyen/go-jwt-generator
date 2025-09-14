package types

type TokenBody struct {
	Subject string `json:"sub"`
	Name    string `json:"name"`
	IAT     int64  `json:"iat"`
	EXP     int64  `json:"exp"`
}

type TokenResponse struct {
	Token string `json:"token"`
}

type TokenValidateResponse struct {
	Valid bool `json:"valid"`
}
