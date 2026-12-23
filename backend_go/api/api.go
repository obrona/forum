package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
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

	config := huma.DefaultConfig("forum backend", "1.0.0")
	config.CreateHooks = nil
	api := humachi.New(router, config)

	huma.Post(api, "/signup", SignUp)
	huma.Post(api, "/login", Login)

	return router
}
