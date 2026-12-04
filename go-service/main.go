package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

var pythonClient = &http.Client{Timeout: 2 * time.Second}

func main() {
	addr := "127.0.0.1:8080"
	log.Printf("Listening on http://%s", addr)
	log.Fatal(http.ListenAndServe(addr, newRouter(&pythonWorker{})))
}

func newRouter(worker *pythonWorker) http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.GetHead)
	router.Get("/health", health)
	router.Get("/health/python", pythonHealth)
	router.Route("/api", func(api chi.Router) {
		api.Get("/examples", examples)
		api.Post("/examples/{name}", worker.openExample)
	})

	return router
}
