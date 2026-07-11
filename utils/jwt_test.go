package utils

import (
	"errors"
	"testing"
	"time"

	"github.com/muratakdere/expense-tracker/config"
)

func TestJWTManagerGenerateAndValidateAccessToken(t *testing.T) {
	manager := NewJWTManager(config.JWTConfig{
		Secret:         "test-secret",
		AccessTokenTTL: time.Minute,
	})

	token, err := manager.GenerateAccessToken(42)
	if err != nil {
		t.Fatalf("GenerateAccessToken() unexpected error: %v", err)
	}

	claims, err := manager.ValidateAccessToken(token)
	if err != nil {
		t.Fatalf("ValidateAccessToken() unexpected error: %v", err)
	}
	if claims.UserID != 42 {
		t.Fatalf("UserID = %d, want 42", claims.UserID)
	}
	if claims.Subject != "42" {
		t.Fatalf("Subject = %q, want %q", claims.Subject, "42")
	}
}

func TestJWTManagerValidateAccessTokenRejectsInvalidToken(t *testing.T) {
	manager := NewJWTManager(config.JWTConfig{
		Secret:         "test-secret",
		AccessTokenTTL: time.Minute,
	})

	_, err := manager.ValidateAccessToken("not-a-token")
	if !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidToken)
	}
}
