package jwtissuer

import (
	"errors"
	"fmt"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Issuer — HS256 + sub = user id (UUID string).
type Issuer struct {
	Secret []byte
	TTL    time.Duration
}

func (i *Issuer) Mint(userID uuid.UUID) (string, error) {
	if userID == uuid.Nil {
		return "", errors.New("empty user ID")
	}
	ttl := i.TTL
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	now := time.Now()
	claims := gojwt.RegisteredClaims{
		Subject:   userID.String(),
		ExpiresAt: gojwt.NewNumericDate(now.Add(ttl)),
		IssuedAt:  gojwt.NewNumericDate(now),
	}
	t := gojwt.NewWithClaims(gojwt.SigningMethodHS256, claims)
	return t.SignedString(i.Secret)
}

// Parse проверяет подпись и срок действия, возвращает user id из sub.
func (i *Issuer) Parse(tokenString string) (uuid.UUID, error) {
	claims := &gojwt.RegisteredClaims{}
	_, err := gojwt.ParseWithClaims(tokenString, claims, func(t *gojwt.Token) (any, error) {
		if _, ok := t.Method.(*gojwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return i.Secret, nil
	})
	if err != nil {
		return uuid.Nil, err
	}
	if claims.Subject == "" {
		return uuid.Nil, errors.New("missing sub")
	}
	id, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, fmt.Errorf("sub: %w", err)
	}
	return id, nil
}
