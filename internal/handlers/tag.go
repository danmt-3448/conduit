package handlers

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

// TagHandler serves tag-related endpoints.
type TagHandler struct{}

// NewTagHandler builds a TagHandler.
func NewTagHandler() *TagHandler {
	return &TagHandler{}
}

// List handles GET /api/tags.
func (h *TagHandler) List(c *echo.Context) error {
	return c.JSON(http.StatusNotImplemented, map[string]string{"message": "list tags not implemented"})
}
