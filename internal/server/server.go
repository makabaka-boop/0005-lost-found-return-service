package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"lostfound/internal/handler"
	"lostfound/internal/middleware"
)

// New 组装全部路由与中间件。
func New(
	health *handler.Health,
	item *handler.ItemHandler,
	claim *handler.ClaimHandler,
	flag *handler.FlagHandler,
	matching *handler.MatchingHandler,
	stats *handler.StatsHandler,
	notif *handler.NotificationHandler,
) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Authenticate)

	r.Get("/healthz", health.ServeHTTP)

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/items", func(r chi.Router) {
			r.Post("/", item.Create)
			r.Get("/", item.List)
			r.Get("/{id}", item.Get)

			r.Post("/{id}/claims", claim.Submit)
			r.Post("/{id}/return", claim.Return)
			r.Get("/{id}/status-logs", claim.StatusLogs)
			r.Post("/{id}/flags", flag.Submit)
			r.Get("/{id}/matches", matching.Suggest)

			r.Group(func(r chi.Router) {
				r.Use(middleware.AdminOnly)
				r.Post("/{id}/close", item.Close)
			})
		})
		r.Route("/claims", func(r chi.Router) {
			r.Group(func(r chi.Router) {
				r.Use(middleware.AdminOnly)
				r.Post("/{id}/verify", claim.Verify)
			})
		})
		r.Route("/notifications", func(r chi.Router) {
			r.Get("/", notif.List)
			r.Post("/read-all", notif.MarkAllRead)
		})
		r.Route("/admin", func(r chi.Router) {
			r.Use(middleware.AdminOnly)
			r.Get("/flags", flag.ListPending)
			r.Post("/flags/review-batch", flag.ReviewBatch)
			r.Post("/flags/{id}/review", flag.Review)
			r.Get("/stats", stats.Report)
		})
	})

	return r
}
