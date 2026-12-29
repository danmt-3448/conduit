package handlers

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

// ArticleHandler serves article-related endpoints.
type ArticleHandler struct{}

// NewArticleHandler builds an ArticleHandler.
func NewArticleHandler() *ArticleHandler {
	return &ArticleHandler{}
}

// List handles GET /api/articles.
func (h *ArticleHandler) List(c *echo.Context) error {
	return c.JSON(http.StatusNotImplemented, map[string]string{"message": "list articles not implemented"})
}

// Get handles GET /api/articles/:slug.
func (h *ArticleHandler) Get(c *echo.Context) error {
	slug := c.Param("slug")
	c.Logger().Info("get article", "slug", slug)
	return c.JSON(http.StatusNotImplemented, map[string]string{"message": "get article not implemented", "slug": slug})
}
