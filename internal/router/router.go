package router

import (
	"github.com/danmt-3448/conduit/internal/handlers"
	"github.com/labstack/echo/v5"
)

// Setup registers every RealWorld route under the /api group.
func Setup(e *echo.Echo) {
	userH := handlers.NewUserHandler()
	articleH := handlers.NewArticleHandler()
	tagH := handlers.NewTagHandler()

	api := e.Group("/api")

	api.GET("/articles", articleH.List)      // GET /api/articles
	api.GET("/articles/:slug", articleH.Get) // GET /api/articles/:slug
	api.GET("/tags", tagH.List)              // GET /api/tags

	users := api.Group("/users")
	users.POST("", userH.Register)    // POST /api/users
	users.POST("/login", userH.Login) // POST /api/users/login
}
