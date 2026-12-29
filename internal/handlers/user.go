package handlers

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

// UserHandler serves user-related endpoints.
type UserHandler struct{}

// NewUserHandler builds a UserHandler.
func NewUserHandler() *UserHandler {
	return &UserHandler{}
}

// Register handles POST /api/users.
func (h *UserHandler) Register(c *echo.Context) error {
	return c.JSON(http.StatusNotImplemented, map[string]string{"message": "register not implemented"})
}

// Login handles POST /api/users/login.
func (h *UserHandler) Login(c *echo.Context) error {
	return c.JSON(http.StatusNotImplemented, map[string]string{"message": "login not implemented"})
}
