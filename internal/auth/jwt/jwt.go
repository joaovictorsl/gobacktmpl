package jwt

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/joaovictorsl/gobacktmpl/internal/errs"
)

const (
	MinSecretSize uint = 32
)

type TokenManager struct {
	hmacSecret []byte
	ttl        time.Duration
}

func NewTokenManager(secret string, ttl time.Duration) (*TokenManager, error) {
	if uint(len(secret)) < MinSecretSize {
		return nil, errs.ErrSecretTooShort
	}
	return &TokenManager{hmacSecret: []byte(secret), ttl: ttl}, nil
}

func (tm *TokenManager) Generate(userID uuid.UUID) (string, time.Time, error) {
	now := time.Now()
	expiresAt := now.Add(tm.ttl)
	claims := jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(expiresAt),
		IssuedAt:  jwt.NewNumericDate(now),
		Subject:   userID.String(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokStr, err := token.SignedString(tm.hmacSecret)

	return tokStr, expiresAt, err
}

func (tm *TokenManager) Validate(tokenString string) (jwt.Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		return tm.hmacSecret, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, errs.ErrTokenExpired
		}

		return nil, errs.ErrInvalidToken
	}

	if !token.Valid {
		return nil, errs.ErrInvalidToken
	}

	return token.Claims, nil
}

func (tm *TokenManager) ValidateSubject(tokenString string) (uuid.UUID, error) {
	claims, err := tm.Validate(tokenString)
	if err != nil {
		return uuid.Nil, err
	}
	sub, err := claims.GetSubject()
	if err != nil {
		return uuid.Nil, errs.ErrInvalidToken
	}
	return uuid.Parse(sub)
}
