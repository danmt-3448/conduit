package models

import "gorm.io/gorm"

// User is an account that can author articles and comments.
type User struct {
	gorm.Model
	Username string `gorm:"uniqueIndex;not null"`
	Email    string `gorm:"uniqueIndex;not null"`
	Password string `gorm:"not null"` // store hash, never plaintext
	Bio      string
	Image    string
}
