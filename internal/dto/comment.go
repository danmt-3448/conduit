package dto

import (
	"time"

	"github.com/danmt-3448/conduit/internal/models"
)

type CommentDTO struct {
	ID        uint       `json:"id"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
	Body      string     `json:"body"`
	Author    ProfileDTO `json:"author"`
}

func ToCommentDTO(c models.Comment) CommentDTO {
	return CommentDTO{ID: c.ID, CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt, Body: c.Body,
		Author: ToProfileDTO(c.Author, false)}
}
