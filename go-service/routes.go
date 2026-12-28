package main

import (
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// route - вызов, который шлюз передаёт сервису: путь под /api -> сервис из config.
type route struct {
	pattern string
	service string
}

// Какие вызовы уходят каждому сервису. Шлюз их только передаёт: сам ничего не проверяет,
// не считает и не меняет. Загрузка файла - отдельное правило: её принимает ingestion,
// а всё остальное - Python API.
var routes = []route{
	{pattern: "/files", service: "ingestion"},
	{pattern: "/*", service: "backend"},
}

func newRouter(cfg config) http.Handler {
	proxies := make(map[string]http.Handler, len(cfg.Services))
	for _, s := range cfg.Services {
		proxies[s.name] = reverseProxy(s.url)
	}
	router := chi.NewRouter()
	router.Use(middleware.GetHead)
	router.Use(allowFrontend(cfg.FrontendURL))
	router.Get("/health", health)
	router.Get("/health/services", servicesHealth(cfg.Services))
	router.Route("/api", func(api chi.Router) {
		api.Get("/health", health)
		for _, r := range routes {
			api.Handle(r.pattern, proxies[r.service])
		}
	})

	return router
}

func reverseProxy(serviceURL string) http.Handler {
	target, err := url.Parse(serviceURL)
	if err != nil {
		panic(err) // неверный адрес в настройках - ошибка запуска, а не запроса
	}
	return httputil.NewSingleHostReverseProxy(target)
}
