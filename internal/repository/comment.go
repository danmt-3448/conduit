package repository

import (
	"context"

	"github.com/danmt-3448/conduit/internal/models"
	"gorm.io/gorm"
)

// CommentRepository is the contract the comment handler depends on.
type CommentRepository interface {
	ListByArticle(ctx context.Context, articleID uint) ([]models.Comment, error)
	Create(ctx context.Context, c *models.Comment) error
}

// commentRepo is the GORM-backed implementation of CommentRepository.
type commentRepo struct {
	db *gorm.DB
}

// NewCommentRepository wires a CommentRepository onto a database handle.
func NewCommentRepository(db *gorm.DB) CommentRepository {
	return &commentRepo{db: db}
}

// ListByArticle returns an article's comments, newest first, each with its
// Author preloaded. An article with no comments yields an empty slice.
func (r *commentRepo) ListByArticle(ctx context.Context, articleID uint) ([]models.Comment, error) {
	comments := make([]models.Comment, 0)
	if err := r.db.WithContext(ctx).
		Preload("Author").
		Where("article_id = ?", articleID).
		Order("created_at DESC").
		Find(&comments).Error; err != nil {
		return nil, err
	}
	return comments, nil
}

// Create inserts a comment and reloads it with its Author preloaded, so the
// caller can map a fully-populated comment to its response shape.
func (r *commentRepo) Create(ctx context.Context, c *models.Comment) error {
	if err := r.db.WithContext(ctx).Create(c).Error; err != nil {
		return err
	}
	return r.db.WithContext(ctx).Preload("Author").First(c, c.ID).Error
}
