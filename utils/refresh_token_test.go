package utils

import "testing"

func TestGenerateRefreshTokenReturnsUniqueTokens(t *testing.T) {
	firstToken, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("GenerateRefreshToken() unexpected error: %v", err)
	}

	secondToken, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("GenerateRefreshToken() unexpected error: %v", err)
	}

	if firstToken == "" {
		t.Fatal("refresh token should not be empty")
	}
	if firstToken == secondToken {
		t.Fatal("generated refresh tokens should be unique")
	}
}

func TestHashRefreshToken(t *testing.T) {
	token := "refresh-token"

	hash := HashRefreshToken(token)

	if hash == "" {
		t.Fatal("hash should not be empty")
	}
	if hash == token {
		t.Fatal("hash should not equal the plain refresh token")
	}
	if len(hash) != 64 {
		t.Fatalf("hash length = %d, want 64", len(hash))
	}
	if hash != HashRefreshToken(token) {
		t.Fatal("hashing the same token should be deterministic")
	}
}
