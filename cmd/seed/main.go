package main

import (
	"log"
	"time"

	"github.com/danmt-3448/conduit/internal/config"
	"github.com/danmt-3448/conduit/internal/models"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	// skipDuplicates returns a fresh session each call: a *gorm.DB carrying a
	// clause must not be reused across Create calls (it keeps stale state).
	skipDuplicates := func() *gorm.DB {
		return db.Clauses(clause.OnConflict{DoNothing: true})
	}

	// author for the seeded articles
	author := models.User{Username: "demo", Email: "demo@conduit.dev", Password: "x"}
	if err := skipDuplicates().Create(&author).Error; err != nil {
		log.Fatal(err)
	}

	tags := []models.Tag{
		{Name: "go"},
		{Name: "echo"},
		{Name: "gorm"},
		{Name: "postgres"},
		{Name: "realworld"},
	}
	if err := skipDuplicates().Create(&tags).Error; err != nil {
		log.Fatal(err)
	}

	// Explicit, increasing CreatedAt so "newest first" ordering is deterministic.
	base := time.Now()
	articles := []models.Article{
		{
			Model:       gorm.Model{CreatedAt: base.Add(-2 * time.Hour)},
			Slug:        "first-article",
			Title:       "First Article",
			Description: "the oldest one",
			Body:        "body of the first article",
			AuthorID:    1,
		},
		{
			Model:       gorm.Model{CreatedAt: base.Add(-1 * time.Hour)},
			Slug:        "second-article",
			Title:       "Second Article",
			Description: "the middle one",
			Body:        "body of the second article",
			AuthorID:    1,
		},
		{
			Model:       gorm.Model{CreatedAt: base},
			Slug:        "third-article",
			Title:       "Third Article",
			Description: "the newest one",
			Body:        "body of the third article",
			AuthorID:    1,
		},
	}
	if err := skipDuplicates().Create(&articles).Error; err != nil {
		log.Fatal(err)
	}

	log.Printf("seeded %d tags, %d articles", len(tags), len(articles))
}
