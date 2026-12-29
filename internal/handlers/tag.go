package handlers

import (
	"net/http"

	"github.com/danmt-3448/conduit/internal/repository"
	"github.com/labstack/echo/v5"
)

// TagHandler serves tag-related endpoints.
type TagHandler struct {
	repo repository.TagRepository
}

// NewTagHandler builds a TagHandler with its repository injected.
func NewTagHandler(repo repository.TagRepository) *TagHandler {
	return &TagHandler{repo: repo}
}

// List handles GET /api/tags and returns {"tags": [...]}.
func (h *TagHandler) List(c *echo.Context) error {
	names, err := h.repo.ListNames(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"tags": names})
}
