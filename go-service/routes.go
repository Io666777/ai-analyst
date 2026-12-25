package main

import (
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func newRouter(cfg config) http.Handler {
	backendURL, err := url.Parse(cfg.BackendURL)
	if err != nil {
		panic(err)
	}
	backend := httputil.NewSingleHostReverseProxy(backendURL)
	router := chi.NewRouter()
	router.Use(middleware.GetHead)
	router.Use(allowFrontend)
	router.Get("/health", health)
	router.Get("/health/services", servicesHealth(cfg.FileImportURL, cfg.StorageURL, cfg.BackendURL))
	router.Handle("/health/python", backend)
	router.Route("/api", func(api chi.Router) {
		api.Get("/health", health)
		api.Post("/files", func(w http.ResponseWriter, r *http.Request) {
			uploadFile(w, r, cfg.FileImportURL, cfg.StorageURL, cfg.BackendURL)
		})
		api.Handle("/*", backend)
	})

	return router
}
