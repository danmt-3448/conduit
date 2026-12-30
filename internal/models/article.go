package models

import "gorm.io/gorm"

// Article is a post written by a User, addressed by a unique slug.
type Article struct {
	gorm.Model
	Slug        string `gorm:"uniqueIndex;not null"`
	Title       string `gorm:"not null"`
	Description string
	Body        string
	AuthorID    uint
	Author      User      // Belongs To (dùng AuthorID)
	Comments    []Comment // Has Many (Comment.ArticleID)
	Tags        []Tag     `gorm:"many2many:article_tags;"` // Many To Many
}
