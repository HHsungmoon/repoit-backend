package auth

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	PID  string `json:"pid"`  // person_id (uuid string)
	Role string `json:"role"` // TEACHER | PARENT | ""
	jwt.RegisteredClaims
}

func GenerateAccessToken(personID, role string, ttl time.Duration) (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return "", ErrJWTSecretNotSet
	}
	now := time.Now()
	claims := &Claims{
		PID:  personID,
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString([]byte(secret))
}

var ErrJWTSecretNotSet = jwt.ErrTokenUnverifiable
