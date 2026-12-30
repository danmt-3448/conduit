package main

import (
	"fmt"
	"log"
	"time"

	"github.com/danmt-3448/conduit/internal/config"
	"github.com/danmt-3448/conduit/internal/models"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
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

	// --- Users: jake, jane (FirstOrCreate theo username -> không tạo trùng) ---
	jake := upsertUser(db, "jake", "jake@conduit.dev")
	jane := upsertUser(db, "jane", "jane@conduit.dev")

	// --- Tags (FirstOrCreate theo name -> bảng tags không có bản ghi trùng) ---
	tagGo := upsertTag(db, "go")
	tagEcho := upsertTag(db, "echo")
	tagGorm := upsertTag(db, "gorm")
	tagPostgres := upsertTag(db, "postgres")
	tagRealworld := upsertTag(db, "realworld")

	// CreatedAt tăng dần để thứ tự "mới nhất trước" xác định được.
	base := time.Now()

	// --- Articles: gán tác giả + gắn 2–3 tag + 3–5 comment mỗi bài ---
	seeds := []struct {
		slug, title, desc, body string
		author                  models.User
		createdAt               time.Time
		tags                    []models.Tag
		commenters              []models.User // mỗi phần tử = 1 comment, do user này viết
	}{
		{
			"first-article", "First Article", "the oldest one", "body of the first article",
			jake, base.Add(-2 * time.Hour),
			[]models.Tag{tagGo, tagEcho},
			[]models.User{jane, jake, jane}, // 3 comment
		},
		{
			"second-article", "Second Article", "the middle one", "body of the second article",
			jane, base.Add(-1 * time.Hour),
			[]models.Tag{tagGo, tagGorm, tagPostgres},
			[]models.User{jake, jane, jake, jane}, // 4 comment
		},
		{
			"third-article", "Third Article", "the newest one", "body of the third article",
			jake, base,
			[]models.Tag{tagRealworld, tagEcho, tagGorm},
			[]models.User{jane, jake, jane, jake, jane}, // 5 comment
		},
	}

	for _, s := range seeds {
		// FirstOrCreate theo slug: Where = điều kiện tìm, Attrs = giá trị dùng khi tạo mới.
		article := models.Article{}
		if err := db.Where(models.Article{Slug: s.slug}).
			Attrs(models.Article{
				Model:       gorm.Model{CreatedAt: s.createdAt},
				Title:       s.title,
				Description: s.desc,
				Body:        s.body,
				AuthorID:    s.author.ID,
			}).
			FirstOrCreate(&article).Error; err != nil {
			log.Fatal(err)
		}

		// Gắn tag qua bảng trung gian. Replace = đặt đúng tập tag này
		// (chạy seed lại không nhân đôi liên kết).
		if err := db.Model(&article).Association("Tags").Replace(s.tags); err != nil {
			log.Fatal(err)
		}

		// Comment: chỉ seed khi bài chưa có comment -> idempotent.
		var n int64
		db.Model(&models.Comment{}).Where("article_id = ?", article.ID).Count(&n)
		if n == 0 {
			comments := make([]models.Comment, 0, len(s.commenters))
			for i, u := range s.commenters {
				comments = append(comments, models.Comment{
					Body:      fmt.Sprintf("Comment #%d on %s", i+1, s.slug),
					ArticleID: article.ID,
					AuthorID:  u.ID,
				})
			}
			if err := db.Create(&comments).Error; err != nil {
				log.Fatal(err)
			}
		}
	}

	log.Println("seed done: 2 users (jake, jane), 5 tags, 3 articles with tags + comments")
}

// upsertUser tìm user theo username, chưa có thì tạo. Trả về bản ghi (đã có ID).
func upsertUser(db *gorm.DB, username, email string) models.User {
	u := models.User{}
	if err := db.Where(models.User{Username: username}).
		Attrs(models.User{Email: email, Password: "x"}).
		FirstOrCreate(&u).Error; err != nil {
		log.Fatal(err)
	}
	return u
}

// upsertTag tìm tag theo name, chưa có thì tạo. Trả về bản ghi (đã có ID).
func upsertTag(db *gorm.DB, name string) models.Tag {
	t := models.Tag{}
	if err := db.Where(models.Tag{Name: name}).FirstOrCreate(&t).Error; err != nil {
		log.Fatal(err)
	}
	return t
}
