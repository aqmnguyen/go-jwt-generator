package utils

import (
	"encoding/json"
	"go-jwt-generator/types"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateToken(t *testing.T) {
	t.Run("GenerateToken", func(t *testing.T) {
		testSecret := "test-secret"
		os.Setenv("JWT_SECRET", testSecret)
		defer os.Unsetenv("JWT_SECRET")

		token, err := GenerateToken(testSecret, jwt.SigningMethodHS256, jwt.MapClaims{
			"sub":  "test-sub",
			"name": "test-name",
			"iat":  time.Now().Unix(),
			"exp":  time.Now().Add(time.Hour).Unix(),
		})

		if err != nil {
			t.Errorf("GenerateToken() failed: %v", err)
		}
		if token == "" {
			t.Errorf("GenerateToken() returned empty token")
		}

	})
}

func TestParseToken(t *testing.T) {
	t.Run("ParseToken", func(t *testing.T) {
		testSecret := "test-secret"
		os.Setenv("JWT_SECRET", testSecret)
		defer os.Unsetenv("JWT_SECRET")

		sub := "test-sub"
		name := "test-name"
		iat := time.Now().Unix()
		exp := time.Now().Add(time.Hour).Unix()

		tokenBody := jwt.MapClaims{
			"sub":  sub,
			"name": name,
			"iat":  iat,
			"exp":  exp,
		}

		token, err := GenerateToken(testSecret, jwt.SigningMethodHS256, tokenBody)

		if err != nil {
			t.Errorf("GenerateToken() failed: %v", err)
		}
		if token == "" {
			t.Errorf("GenerateToken() returned empty token")
		}

		parsedToken, err := ParseToken(token, testSecret)

		if err != nil {
			t.Errorf("ParseToken() failed: %v", err)
		}
		if parsedToken == nil {
			t.Fatal("ParseToken() returned nil token")
		}

		if parsedToken.Claims == nil {
			t.Fatal("ParseToken() returned nil claims")
		}

		claims := parsedToken.Claims.(jwt.MapClaims)

		if claims["sub"] != sub {
			t.Errorf("ParseToken() returned %q, expected %q", claims["sub"], sub)
		}
		if claims["name"] != name {
			t.Errorf("ParseToken() returned %q, expected %q", claims["name"], name)
		}

	})
}

func TestGetSecret(t *testing.T) {

	t.Run("Secret is set", func(t *testing.T) {
		testSecret := "test-secret"
		os.Setenv("JWT_SECRET", testSecret)
		defer os.Unsetenv("JWT_SECRET")

		secret, err := GetSecret()

		if err != nil {
			t.Errorf("GetSecret() failed: %v", err)
		}
		if secret != testSecret {
			t.Errorf("GetSecret() returned %q, expected %q", secret, testSecret)
		}
	})

	t.Run("Secret is empty", func(t *testing.T) {
		os.Setenv("JWT_SECRET", "")
		defer os.Unsetenv("JWT_SECRET")

		secret, err := GetSecret()

		if err == nil {
			t.Error("Expected error for empty secret, got none")
		}
		if secret != "" {
			t.Errorf("GetSecret() is not empty got %q", secret)
		}
	})

	t.Run("Secret is not set", func(t *testing.T) {
		os.Unsetenv("JWT_SECRET")
		defer os.Unsetenv("JWT_SECRET")

		secret, err := GetSecret()

		if err == nil {
			t.Error("Expected error for not set secret, got none")
		}
		if secret != "" {
			t.Errorf("GetSecret() is not empty got %q", secret)
		}
	})
}

func TestWriteError(t *testing.T) {

	t.Run("WriteError", func(t *testing.T) {
		writer := httptest.NewRecorder()
		status := http.StatusInternalServerError
		code := "INTERNAL_SERVER_ERROR"
		message := "Internal server error"
		WriteError(writer, status, code, message)

		if writer.Code != status {
			t.Errorf("WriteError() returned %d, expected %d", writer.Code, status)
		}

		var response types.ErrorResponse
		err := json.Unmarshal(writer.Body.Bytes(), &response)
		if err != nil {
			t.Fatalf("Failed to parse JSON: %v", err)
		}

		if response.Error.Code != code {
			t.Errorf("WriteError() returned %q, expected %q", response.Error.Code, code)
		}
		if response.Error.Message != message {
			t.Errorf("WriteError() returned %q, expected %q", response.Error.Message, message)
		}

	})
}
