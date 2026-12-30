package models

import "gorm.io/gorm"

// Comment is a message a User leaves on an Article.
type Comment struct {
	gorm.Model
	Body      string
	ArticleID uint
	AuthorID  uint
	Author    User // Belongs To (dùng AuthorID)
}
