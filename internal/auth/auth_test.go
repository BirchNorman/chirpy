package auth

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestHash(t *testing.T) {
	hash, err := HashPassword("123456")
	if err != nil {
		t.Errorf("TestHash HashPassword error: %v", err)
	}
	CheckPasswordHash("123456", hash)
	if err != nil {
		t.Errorf("TestHash CheckPassword error: %v", err)
	}
}

func TestJWT(t *testing.T) {
	userID := uuid.New()
	tokenSecret := "Secret"
	expiresIn := time.Hour

	tokenString, err := MakeJWT(userID, tokenSecret, expiresIn)
	if err != nil {
		t.Errorf("TestJWT MakeJWT error: %v", err)
	}
	userID, err = ValidateJWT(tokenString, tokenSecret)
	if err != nil {
		t.Errorf("TestJWT ValidateJWT error: %v", err)
	}
	fmt.Print(userID)
}

func TestGetBearerToken(t *testing.T) {

	headers := http.Header{}
	headers.Add("Authorization", "Bearer TOKEN_STRING")
	token, err := GetBearerToken(headers)
	if err != nil {
		t.Errorf("TestGetBearerToken GetBearerToken error: %v", err)
	}
	if token != "TOKEN_STRING" {
		t.Errorf("TestGetBearerToken GetBearerToken error: %v", token)
	}
}
