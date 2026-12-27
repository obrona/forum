package api

import (
	"log"
	"net/http"

	"backend_go/db"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/danielgtaylor/huma/v2/sse"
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
	sse.Register(protected, huma.Operation{
		OperationID: "stream-post-updates",
		Method:      http.MethodGet,
		Path:        "/posts/{topic_id}/stream",
	}, map[string]any{
		"update": db.Post{},
		"resync": PostResync{},
	}, StreamPostUpdates)
	huma.Get(protected, "/my-posts/cursor", CursorGetPosts)

	huma.Get(protected, "/comments/{post_id}", GetComments)
	huma.Post(protected, "/comments", CreateComment)
	huma.Patch(protected, "/comments", UpdateComment)
	sse.Register(protected, huma.Operation{
		OperationID: "stream-comment-updates",
		Method:      http.MethodGet,
		Path:        "/comments/{post_id}/stream",
	}, map[string]any{
		"update": db.Comment{},
		"resync": CommentResync{},
	}, StreamCommentUpdates)
	sse.Register(protected, huma.Operation{
		OperationID: "stream-comment-post-updates",
		Method:      http.MethodGet,
		Path:        "/comments-post/{post_id}/stream",
	}, map[string]any{
		"update": db.Post{},
		"resync": PostResync{},
	}, StreamCommentPostUpdates)

	return router
}

func databaseError(err error) error {
	log.Printf("database error: %v", err)
	return huma.Error500InternalServerError("Internal Server Error")
}
