package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	addr := "127.0.0.1:8080"
	log.Printf("Listening on http://%s", addr)
	log.Fatal(http.ListenAndServe(addr, newRouter(&pythonWorker{})))
}

func newRouter(worker *pythonWorker) http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.GetHead)
	router.Use(allowFrontend)
	router.Get("/health", health)
	router.Get("/health/python", worker.command("ping", false))
	router.Route("/api", func(api chi.Router) {
		api.Get("/health", health)
		api.Post("/files", worker.upload)
		api.Get("/examples", examples)
		api.Post("/examples/{name}", worker.openExample)
		api.Get("/options", worker.command("options", false))
		api.Put("/session/mapping", worker.setMapping)
		api.Put("/session/settings", worker.command("settings", true))
		api.Delete("/session", worker.command("delete_session", true))
		api.Route("/analysis", func(analysis chi.Router) {
			analysis.Get("/overview", worker.overview)
			analysis.Get("/daily", worker.command("daily", true))
			analysis.Get("/top", worker.command("top", true))
			analysis.Get("/catalog", worker.command("catalog", true))
			analysis.Get("/items", worker.command("items", true))
			analysis.Get("/item", worker.command("item", true))
			analysis.Get("/item/days", worker.command("item_days", true))
			analysis.Get("/compare", worker.command("compare", true))
			analysis.Post("/forecast", worker.command("forecast", true))
		})
	})

	return router
}
