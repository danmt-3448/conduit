package repository

import (
	"context"

	"github.com/danmt-3448/conduit/internal/models"
	"gorm.io/gorm"
)

// ArticleRepository is the contract the article handler depends on.
type ArticleRepository interface {
	List(ctx context.Context) ([]models.Article, error)
	FindBySlug(ctx context.Context, slug string) (*models.Article, error)
	Create(ctx context.Context, a *models.Article, tagList []string) error
	Update(ctx context.Context, a *models.Article) error
	Delete(ctx context.Context, a *models.Article) error
}

// articleRepo is the GORM-backed implementation of ArticleRepository.
type articleRepo struct {
	db *gorm.DB
}

// NewArticleRepository wires an ArticleRepository onto a database handle.
func NewArticleRepository(db *gorm.DB) ArticleRepository {
	return &articleRepo{db: db}
}

// List returns every article, newest first. An empty table yields an empty
// slice, never nil.
func (r *articleRepo) List(ctx context.Context) ([]models.Article, error) {
	list := make([]models.Article, 0)

	if err := r.db.WithContext(ctx).
		Preload("Author").
		Preload("Tags").
		Order("created_at DESC").
		Find(&list).
		Error; err != nil {
		return nil, err
	}
	return list, nil
}

// FindBySlug returns the article with the given slug, or gorm.ErrRecordNotFound
// when none exists.
func (r *articleRepo) FindBySlug(ctx context.Context, slug string) (*models.Article, error) {
	var a models.Article
	if err := r.db.WithContext(ctx).
		Preload("Author").
		Preload("Tags").
		Where("slug = ?", slug).
		First(&a).
		Error; err != nil {
		return nil, err
	}
	return &a, nil
}

// Create inserts a new article.
func (r *articleRepo) Create(ctx context.Context, a *models.Article, tagList []string) error {
	tags := make([]models.Tag, 0, len(tagList))
	for _, name := range tagList {
		var tag models.Tag
		if err := r.db.WithContext(ctx).Where(models.Tag{Name: name}).FirstOrCreate(&tag).Error; err != nil {
			return err
		}
		tags = append(tags, tag)
	}
	a.Tags = tags
	return r.db.WithContext(ctx).Create(a).Error
}

// Update writes an existing article back (it must already carry its ID).
func (r *articleRepo) Update(ctx context.Context, a *models.Article) error {
	return r.db.WithContext(ctx).Save(a).Error
}

// Delete soft-deletes an article (sets deleted_at via gorm.Model).
func (r *articleRepo) Delete(ctx context.Context, a *models.Article) error {
	return r.db.WithContext(ctx).Delete(a).Error
}
