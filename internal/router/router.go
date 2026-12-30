package router

import (
	"github.com/danmt-3448/conduit/internal/handlers"
	"github.com/danmt-3448/conduit/internal/middleware"
	"github.com/danmt-3448/conduit/internal/repository"
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

// Setup builds repositories and handlers, then registers every route under
// /api. jwtSecret signs the tokens the user handler mints.
func Setup(e *echo.Echo, db *gorm.DB, jwtSecret []byte) {
	// repositories (DB layer)
	tagRepo := repository.NewTagRepository(db)
	articleRepo := repository.NewArticleRepository(db)
	commentRepo := repository.NewCommentRepository(db)
	userRepo := repository.NewUserRepository(db)

	// handlers (HTTP layer) — repositories injected via constructor
	userH := handlers.NewUserHandler(userRepo, jwtSecret)
	articleH := handlers.NewArticleHandler(articleRepo)
	tagH := handlers.NewTagHandler(tagRepo)
	commentH := handlers.NewCommentHandler(articleRepo, commentRepo, userRepo)

	authMW := middleware.Auth(jwtSecret) // requires a valid token on the routes it guards

	api := e.Group("/api")

	// Reads are public; writes require a token (câu b). Pass authMW per-route so
	// GET stays open while POST/PUT/DELETE are guarded.
	api.GET("/articles", articleH.List)                            // public
	api.POST("/articles", articleH.Create, authMW)                 // auth
	api.GET("/articles/:slug", articleH.Get)                       // public
	api.PUT("/articles/:slug", articleH.Update, authMW)            // auth
	api.DELETE("/articles/:slug", articleH.Delete, authMW)         // auth
	api.GET("/articles/:slug/comments", commentH.List)             // public
	api.POST("/articles/:slug/comments", commentH.Create, authMW) // auth
	api.GET("/tags", tagH.List)                                    // public

	api.GET("/profiles/:username", userH.GetProfile) // public

	users := api.Group("/users")
	users.POST("", userH.Register)    // POST /api/users       (public)
	users.POST("/login", userH.Login) // POST /api/users/login (public)

	user := api.Group("/user", authMW) // every route here requires a valid token
	user.GET("", userH.Current)        // GET /api/user
	user.PUT("", userH.Update)         // PUT /api/user
}
