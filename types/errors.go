package types

type ErrorResponse struct {
	Error APIError `json:"error"`
}

type APIError struct {
	Code      string `json:"code"`       // e.g. "TOKEN_EXPIRED"
	Message   string `json:"message"`    // e.g. "The provided token has expired"
	Status    int    `json:"status"`     // mirrors HTTP status code
	RequestID string `json:"request_id"` // unique identifier for the request
}
