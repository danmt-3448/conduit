package repository

import (
	"context"

	"github.com/danmt-3448/conduit/internal/models"
	"gorm.io/gorm"
)

// UserRepository is the contract for user lookups shared across handlers.
type UserRepository interface {
	FindByUsername(ctx context.Context, username string) (*models.User, error)
}

// userRepo is the GORM-backed implementation of UserRepository.
type userRepo struct {
	db *gorm.DB
}

// NewUserRepository wires a UserRepository onto a database handle.
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepo{db: db}
}

// FindByUsername returns the user with the given username, or
// gorm.ErrRecordNotFound when none exists.
func (r *userRepo) FindByUsername(ctx context.Context, username string) (*models.User, error) {
	var u models.User
	if err := r.db.WithContext(ctx).Where("username = ?", username).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}
