package main

import (
	"net/http"

	"github.com/danmt-3448/conduit/internal/config"
	"github.com/danmt-3448/conduit/internal/models"
	"github.com/danmt-3448/conduit/internal/router"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v5"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	e := echo.New()

	// Load .env when present; real environment variables still win.
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		e.Logger.Error("failed to load config", "error", err)
		return
	}

	// TranslateError maps driver errors (e.g. Postgres unique violation 23505)
	// to GORM's typed errors, so handlers can match gorm.ErrDuplicatedKey.
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{TranslateError: true})
	if err != nil {
		e.Logger.Error("failed to connect database", "error", err)
		return
	}

	if err := db.AutoMigrate(
		&models.User{},
		&models.Article{},
		&models.Comment{},
		&models.Tag{},
	); err != nil {
		e.Logger.Error("failed to migrate database", "error", err)
		return
	}

	e.GET("/api/ping", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"message": "pong"})
	})

	router.Setup(e, db, []byte(cfg.JWTSecret))

	for _, r := range e.Router().Routes() {
		e.Logger.Info("route registered", "method", r.Method, "path", r.Path)
	}

	if err := e.Start(":8080"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}
