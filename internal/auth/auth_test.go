package auth

import (
	"testing"
)

func TestAuth(t *testing.T) {
	hash, err := HashPassword("123456")
	if err != nil {
		t.Errorf("TestAuth HashPassword error: %v", err)
	}
	CheckPasswordHash("123456", hash)
	if err != nil {
		t.Errorf("TestAuth CheckPassword error: %v", err)
	}
}
