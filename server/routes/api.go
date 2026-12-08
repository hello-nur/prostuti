package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api"
)

// API serves the Android app under /api/v1.
func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Get("/catalog", api.Catalog).Middleware(middleware.ThrottlePerMinute(30))
	route.Get("/questions", api.Questions).Middleware(middleware.ThrottlePerMinute(60).WithBucket("api-questions"))
	route.Post("/reports", api.Report).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-reports"))
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"app": "prostuti", "laravel": laravel.Version})
}
