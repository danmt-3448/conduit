package repository

import (
	"context"

	"github.com/danmt-3448/conduit/internal/models"
	"gorm.io/gorm"
)

// TagRepository is the contract handlers depend on; it hides GORM behind an
// interface so a fake can replace it in tests.
type TagRepository interface {
	ListNames(ctx context.Context) ([]string, error)
}

// tagRepo is the GORM-backed implementation of TagRepository.
type tagRepo struct {
	db *gorm.DB
}

// NewTagRepository wires a TagRepository onto a database handle.
func NewTagRepository(db *gorm.DB) TagRepository {
	return &tagRepo{db: db}
}

// ListNames returns every tag name. An empty table yields [], never nil, so the
// JSON response is "[]" instead of "null".
func (r *tagRepo) ListNames(ctx context.Context) ([]string, error) {
	names := make([]string, 0)
	if err := r.db.WithContext(ctx).Model(&models.Tag{}).Pluck("name", &names).Error; err != nil {
		return nil, err
	}
	if names == nil {
		names = make([]string, 0)
	}
	return names, nil
}
