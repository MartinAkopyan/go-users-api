package auth

import (
	"strconv"
	"time"

	"github.com/MartinAkopyan/go-users-api/internal/domain"
	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

type JWTManager struct {
	secret []byte
	ttl    time.Duration
}

func NewJWTManager(secret string, ttl time.Duration) *JWTManager {
	return &JWTManager{secret: []byte(secret), ttl: ttl}
}

func (m *JWTManager) Issue(ID int64, role domain.Role) (string, error) {
	now := time.Now()

	claims := Claims{Role: string(role), RegisteredClaims: jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(ID, 10),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(m.ttl)),
	}}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(m.secret)
}
