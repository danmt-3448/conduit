package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/danmt-3448/conduit/internal/models"
	"github.com/danmt-3448/conduit/internal/repository"
	"github.com/gosimple/slug"
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

// ArticleResponse is the RealWorld-shaped view of an article. It deliberately
// omits gorm.Model internals (ID, DeletedAt) and uses camelCase JSON keys.
type ArticleResponse struct {
	Slug        string    `json:"slug"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Body        string    `json:"body"`
	TagList     []string  `json:"tagList"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// toArticleResponse maps a model to its response shape (requirement: never
// return the model directly). TagList is empty until article-tag links exist.
func toArticleResponse(a models.Article) ArticleResponse {
	return ArticleResponse{
		Slug:        a.Slug,
		Title:       a.Title,
		Description: a.Description,
		Body:        a.Body,
		TagList:     make([]string, 0),
		CreatedAt:   a.CreatedAt,
		UpdatedAt:   a.UpdatedAt,
	}
}

// CreateArticleReq is the RealWorld-wrapped body for POST /api/articles.
type CreateArticleReq struct {
	Article struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Body        string `json:"body"`
	} `json:"article"`
}

// UpdateArticleReq uses pointers so an absent field (nil) is distinguishable
// from an empty one — only provided fields are applied.
type UpdateArticleReq struct {
	Article struct {
		Title       *string `json:"title"`
		Description *string `json:"description"`
		Body        *string `json:"body"`
	} `json:"article"`
}

// ArticleHandler serves article-related endpoints.
type ArticleHandler struct {
	repo repository.ArticleRepository
}

// NewArticleHandler builds an ArticleHandler with its repository injected.
func NewArticleHandler(repo repository.ArticleRepository) *ArticleHandler {
	return &ArticleHandler{repo: repo}
}

// List handles GET /api/articles and returns {"articles": [...], "articlesCount": N}.
func (h *ArticleHandler) List(c *echo.Context) error {
	list, err := h.repo.List(c.Request().Context())
	if err != nil {
		return err
	}

	articles := make([]ArticleResponse, 0, len(list))
	for _, a := range list {
		articles = append(articles, toArticleResponse(a))
	}

	return c.JSON(http.StatusOK, map[string]any{
		"articles":      articles,
		"articlesCount": len(articles),
	})
}

// Get handles GET /api/articles/:slug and returns {"article": {...}} or 404.
func (h *ArticleHandler) Get(c *echo.Context) error {
	slug := c.Param("slug")

	a, err := h.repo.FindBySlug(c.Request().Context(), slug)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return echo.NewHTTPError(http.StatusNotFound, "article not found")
	}
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, map[string]any{"article": toArticleResponse(*a)})
}

// Create handles POST /api/articles. The slug is derived from the title; the
// client never sends it.
func (h *ArticleHandler) Create(c *echo.Context) error {
	var req CreateArticleReq
	if err := c.Bind(&req); err != nil {
		return err // malformed JSON -> 400
	}
	if req.Article.Title == "" {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, "title is required")
	}

	a := models.Article{
		Slug:        slug.Make(req.Article.Title),
		Title:       req.Article.Title,
		Description: req.Article.Description,
		Body:        req.Article.Body,
		AuthorID:    1, // no auth yet; fixed demo author
	}
	if err := h.repo.Create(c.Request().Context(), &a); err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, map[string]any{"article": toArticleResponse(a)})
}

// Update handles PUT /api/articles/:slug. Only fields present in the body are
// applied; changing the title regenerates the slug.
func (h *ArticleHandler) Update(c *echo.Context) error {
	var req UpdateArticleReq
	if err := c.Bind(&req); err != nil {
		return err // malformed JSON -> 400
	}

	a, err := h.repo.FindBySlug(c.Request().Context(), c.Param("slug"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return echo.NewHTTPError(http.StatusNotFound, "article not found")
	}
	if err != nil {
		return err
	}

	if req.Article.Title != nil {
		a.Title = *req.Article.Title
		a.Slug = slug.Make(*req.Article.Title) // title changed -> new slug
	}
	if req.Article.Description != nil {
		a.Description = *req.Article.Description
	}
	if req.Article.Body != nil {
		a.Body = *req.Article.Body
	}

	if err := h.repo.Update(c.Request().Context(), a); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, map[string]any{"article": toArticleResponse(*a)})
}

// Delete handles DELETE /api/articles/:slug and returns 204 on success.
func (h *ArticleHandler) Delete(c *echo.Context) error {
	a, err := h.repo.FindBySlug(c.Request().Context(), c.Param("slug"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return echo.NewHTTPError(http.StatusNotFound, "article not found")
	}
	if err != nil {
		return err
	}

	if err := h.repo.Delete(c.Request().Context(), a); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}
