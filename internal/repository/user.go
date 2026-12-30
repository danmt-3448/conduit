package repository

import (
	"context"

	"github.com/danmt-3448/conduit/internal/models"
	"gorm.io/gorm"
)

// UserRepository is the contract for user lookups shared across handlers.
type UserRepository interface {
	FindByID(ctx context.Context, id uint) (*models.User, error)
	FindByUsername(ctx context.Context, username string) (*models.User, error)
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	Create(ctx context.Context, u *models.User) error
	Update(ctx context.Context, u *models.User) error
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

// FindByID returns the user with the given primary key, or
// gorm.ErrRecordNotFound when none exists.
func (r *userRepo) FindByID(ctx context.Context, id uint) (*models.User, error) {
	var u models.User
	if err := r.db.WithContext(ctx).First(&u, id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

// FindByEmail returns the user with the given email, or
// gorm.ErrRecordNotFound when none exists.
func (r *userRepo) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var u models.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

// Create inserts a new user. A duplicate email or username trips the DB's
// unique index and surfaces as a gorm.ErrDuplicatedKey error, which the handler
// maps to a 409 (câu c).
func (r *userRepo) Create(ctx context.Context, u *models.User) error {
	return r.db.WithContext(ctx).Create(u).Error
}

// Update persists changes to an existing user. Like Create, a conflicting email
// or username surfaces as gorm.ErrDuplicatedKey for the handler to map to 409.
func (r *userRepo) Update(ctx context.Context, u *models.User) error {
	return r.db.WithContext(ctx).Save(u).Error
}
