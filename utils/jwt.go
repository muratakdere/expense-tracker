package utils

import (
	"fmt"
	"strconv"
	"time"

	"github.com/muratakdere/expense-tracker/config"

	"github.com/golang-jwt/jwt/v5"
)

type JWTManager struct {
	secret         []byte
	accessTokenTTL time.Duration
}

type AccessTokenClaims struct {
	UserID uint64 `json:"user_id"`
	jwt.RegisteredClaims
}

func NewJWTManager(config config.JWTConfig) *JWTManager {
	return &JWTManager{
		secret:         []byte(config.Secret),
		accessTokenTTL: config.AccessTokenTTL,
	}
}

func (m *JWTManager) GenerateAccessToken(userID uint64) (string, error) {
	now := time.Now()

	claims := AccessTokenClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(userID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.accessTokenTTL)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}

	return signedToken, nil
}
