package handlers

import (
	"errors"
	"net/http"

	"github.com/danmt-3448/conduit/internal/dto"
	"github.com/danmt-3448/conduit/internal/repository"
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

// UserHandler serves user- and profile-related endpoints.
type UserHandler struct {
	users repository.UserRepository
}

// NewUserHandler builds a UserHandler with its repository injected.
func NewUserHandler(users repository.UserRepository) *UserHandler {
	return &UserHandler{users: users}
}

// Register handles POST /api/users.
func (h *UserHandler) Register(c *echo.Context) error {
	return c.JSON(http.StatusNotImplemented, map[string]string{"message": "register not implemented"})
}

// Login handles POST /api/users/login.
func (h *UserHandler) Login(c *echo.Context) error {
	return c.JSON(http.StatusNotImplemented, map[string]string{"message": "login not implemented"})
}

// GetProfile handles GET /api/profiles/:username and returns
// {"profile": {...}} or 404 when the username does not exist. `following` is
// fixed false until the follow feature exists.
func (h *UserHandler) GetProfile(c *echo.Context) error {
	u, err := h.users.FindByUsername(c.Request().Context(), c.Param("username"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return echo.NewHTTPError(http.StatusNotFound, "profile not found")
	}
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, map[string]any{"profile": dto.ToProfileDTO(*u, false)})
}
