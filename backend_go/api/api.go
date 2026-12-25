package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func InitAPI() http.Handler {
	router := chi.NewMux()
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "POST", "PUT", "QUERY"},
		AllowedHeaders: []string{"*"},
		MaxAge:         600,
	}))
	router.Use(middleware.Logger)

	config := huma.DefaultConfig("forum backend", "1.0.0")
	config.CreateHooks = nil
	api := humachi.New(router, config)

	protected := huma.NewGroup(api)
	protected.UseMiddleware(AuthJWT(api))

	huma.Post(api, "/signup", SignUp)
	huma.Post(api, "/login", Login)
	huma.Get(protected, "/refresh-token", RefreshToken)
	huma.Patch(protected, "/update-login-info", UpdateLoginInfo)

	huma.Get(protected, "/topics", GetAllTopics)
	huma.Get(protected, "/posts/{topic_id}", GetPosts)
	huma.Get(protected, "/post/{post_id}", GetPost)
	huma.Post(protected, "/posts", CreatePost)
	huma.Patch(protected, "/posts", UpdatePost)

	return router
}
