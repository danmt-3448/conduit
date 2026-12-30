// Package middleware holds HTTP middleware: JWT auth, and later optional-auth
// and ownership checks.
package middleware

import (
	"net/http"

	"github.com/danmt-3448/conduit/internal/auth"
	"github.com/golang-jwt/jwt/v5"
	echojwt "github.com/labstack/echo-jwt/v5"
	"github.com/labstack/echo/v5"
)

// Auth builds the JWT middleware that guards protected routes. RealWorld sends
// "Authorization: Token <jwt>", so TokenLookup strips the "Token " prefix — the
// trailing space matters; without it every request 401s. NewClaimsFunc parses
// the token into our own Claims so handlers can read UserID.
func Auth(jwtSecret []byte) echo.MiddlewareFunc {
	return echojwt.WithConfig(echojwt.Config{
		SigningKey:  jwtSecret,
		TokenLookup: "header:Authorization:Token ",
		NewClaimsFunc: func(c *echo.Context) jwt.Claims {
			return new(auth.Claims)
		},
		// Câu (d): a missing or invalid token both return the same 401 in the
		// RealWorld {"errors": {...}} shape, instead of echo-jwt's default
		// {"message": "..."}.
		ErrorHandler: func(c *echo.Context, err error) error {
			return c.JSON(http.StatusUnauthorized, map[string]any{
				"errors": map[string][]string{"token": {"required or invalid"}},
			})
		},
	})
}
