package handlers

import (
	"errors"
	"net/http"

	"github.com/danmt-3448/conduit/internal/dto"
	"github.com/danmt-3448/conduit/internal/models"
	"github.com/danmt-3448/conduit/internal/repository"
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

// CreateCommentReq is the RealWorld-wrapped body for
// POST /api/articles/:slug/comments.
type CreateCommentReq struct {
	Comment struct {
		Body string `json:"body"`
	} `json:"comment"`
}

// CommentHandler serves the comment endpoints nested under an article slug. It
// needs the article repo (to resolve the slug and 404), the user repo (to load
// the author from the JWT claims) and the comment repo.
type CommentHandler struct {
	articles repository.ArticleRepository
	comments repository.CommentRepository
	users    repository.UserRepository
}

// NewCommentHandler builds a CommentHandler with its repositories injected.
func NewCommentHandler(articles repository.ArticleRepository, comments repository.CommentRepository, users repository.UserRepository) *CommentHandler {
	return &CommentHandler{articles: articles, comments: comments, users: users}
}

// List handles GET /api/articles/:slug/comments and returns {"comments": [...]}
// (newest first, each with its author) or 404 when the slug does not exist.
func (h *CommentHandler) List(c *echo.Context) error {
	a, err := h.articles.FindBySlug(c.Request().Context(), c.Param("slug"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return echo.NewHTTPError(http.StatusNotFound, "article not found")
	}
	if err != nil {
		return err
	}

	list, err := h.comments.ListByArticle(c.Request().Context(), a.ID)
	if err != nil {
		return err
	}

	comments := make([]dto.CommentDTO, 0, len(list))
	for _, cm := range list {
		comments = append(comments, dto.ToCommentDTO(cm))
	}

	return c.JSON(http.StatusOK, map[string]any{"comments": comments})
}

// Create handles POST /api/articles/:slug/comments. The author is the user in
// the JWT, read from the verified claims.
func (h *CommentHandler) Create(c *echo.Context) error {
	a, err := h.articles.FindBySlug(c.Request().Context(), c.Param("slug"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return echo.NewHTTPError(http.StatusNotFound, "article not found")
	}
	if err != nil {
		return err
	}

	author, err := h.users.FindByID(c.Request().Context(), CurrentUserID(c))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return echo.NewHTTPError(http.StatusUnauthorized, "unknown user")
	}
	if err != nil {
		return err
	}

	var req CreateCommentReq
	if err := c.Bind(&req); err != nil {
		return err // malformed JSON -> 400
	}
	if req.Comment.Body == "" {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, "body is required")
	}

	comment := models.Comment{
		Body:      req.Comment.Body,
		ArticleID: a.ID,
		AuthorID:  author.ID,
	}
	if err := h.comments.Create(c.Request().Context(), &comment); err != nil {
		return err
	}
	comment.Author = *author // populate for the response; Create only set AuthorID

	return c.JSON(http.StatusCreated, map[string]any{"comment": dto.ToCommentDTO(comment)})
}
