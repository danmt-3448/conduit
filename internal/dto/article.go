package dto

import (
	"time"

	"github.com/danmt-3448/conduit/internal/models"
)

// ArticleDTO is the RealWorld-shaped view of an article. It omits gorm.Model
// internals (ID, DeletedAt) and uses camelCase JSON keys.
type ArticleDTO struct {
	Slug           string     `json:"slug"`
	Title          string     `json:"title"`
	Description    string     `json:"description"`
	Body           string     `json:"body"`
	TagList        []string   `json:"tagList"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
	Favorited      bool       `json:"favorited"`
	FavoritesCount int        `json:"favoritesCount"`
	Author         ProfileDTO `json:"author"`
}

// ToArticleDTO maps an article model to its response shape. Author and Tags must
// be preloaded by the caller, otherwise author is empty and tagList is empty.
// favorited/favoritesCount are fixed until the favorite feature exists.
func ToArticleDTO(a models.Article) ArticleDTO {
	tagList := make([]string, 0, len(a.Tags))
	for _, t := range a.Tags {
		tagList = append(tagList, t.Name)
	}

	return ArticleDTO{
		Slug:           a.Slug,
		Title:          a.Title,
		Description:    a.Description,
		Body:           a.Body,
		TagList:        tagList,
		CreatedAt:      a.CreatedAt,
		UpdatedAt:      a.UpdatedAt,
		Favorited:      false,
		FavoritesCount: 0,
		Author:         ToProfileDTO(a.Author, false),
	}
}
