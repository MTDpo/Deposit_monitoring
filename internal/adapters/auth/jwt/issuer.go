package jwt

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Issuer — HS256 + sub = user id, ничего хитрого.
type Issuer struct {
	Secret []byte
	TTL    time.Duration
}

func (i *Issuer) Mint(userID string) (string, error) {
	if userID == "" {
		return "", errors.New("empty user id")
	}
	if i.TTL <= 0 {
		i.TTL = 24 * time.Hour
	}
	claims := jwt.RegisteredClaims{
		Subject:   userID,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(i.TTL)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(i.Secret)
}

// Parse — вытаскиваем sub, если подпись сошлась.
func (i *Issuer) Parse(token string) (userID string, err error) {
	if len(i.Secret) == 0 {
		return "", errors.New("jwt: empty secret")
	}
	var claims jwt.RegisteredClaims
	parsed, err := jwt.ParseWithClaims(token, &claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method %v", t.Header["alg"])
		}
		return i.Secret, nil
	})
	if err != nil {
		return "", fmt.Errorf("jwt: %w", err)
	}
	if !parsed.Valid || claims.Subject == "" {
		return "", errors.New("jwt: invalid token")
	}
	return claims.Subject, nil
}
