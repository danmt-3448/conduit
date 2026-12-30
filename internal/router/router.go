package router

import (
	"github.com/danmt-3448/conduit/internal/handlers"
	"github.com/danmt-3448/conduit/internal/repository"
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

// Setup builds repositories and handlers, then registers every route under /api.
func Setup(e *echo.Echo, db *gorm.DB) {
	// repositories (DB layer)
	tagRepo := repository.NewTagRepository(db)
	articleRepo := repository.NewArticleRepository(db)
	commentRepo := repository.NewCommentRepository(db)
	userRepo := repository.NewUserRepository(db)

	// handlers (HTTP layer) — repositories injected via constructor
	userH := handlers.NewUserHandler(userRepo)
	articleH := handlers.NewArticleHandler(articleRepo)
	tagH := handlers.NewTagHandler(tagRepo)
	commentH := handlers.NewCommentHandler(articleRepo, commentRepo, userRepo)

	api := e.Group("/api")

	api.GET("/articles", articleH.List)                   // GET    /api/articles
	api.POST("/articles", articleH.Create)                // POST   /api/articles
	api.GET("/articles/:slug", articleH.Get)              // GET    /api/articles/:slug
	api.PUT("/articles/:slug", articleH.Update)           // PUT    /api/articles/:slug
	api.DELETE("/articles/:slug", articleH.Delete)        // DELETE /api/articles/:slug
	api.GET("/articles/:slug/comments", commentH.List)    // GET  /api/articles/:slug/comments
	api.POST("/articles/:slug/comments", commentH.Create) // POST /api/articles/:slug/comments
	api.GET("/tags", tagH.List)                           // GET  /api/tags

	api.GET("/profiles/:username", userH.GetProfile) // GET /api/profiles/:username

	users := api.Group("/users")
	users.POST("", userH.Register)    // POST /api/users
	users.POST("/login", userH.Login) // POST /api/users/login
}
