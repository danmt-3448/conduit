package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims is the JWT payload: a custom user id plus the standard registered
// claims (exp, iat). The payload is only base64-encoded, never encrypted, so it
// must never carry secrets like a password.
type Claims struct {
	UserID uint `json:"uid"`
	jwt.RegisteredClaims
}

// GenerateToken mints an HS256 token for the given user id, valid for 72 hours.
// secret signs and later verifies the token, so it must match the key used by
// the auth middleware; keep it in the environment, never hard-coded.
func GenerateToken(uid uint, secret []byte) (string, error) {
	claims := Claims{
		UserID: uid,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(72 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(secret)
}
