package main

import (
	"os"
	"strings"
)

// service - микросервис, чьи вызовы собирает шлюз.
type service struct {
	name       string // в таблице маршрутов и в ответе /health/services
	url        string
	healthPath string // по какому пути узнать, жив ли сервис
}

type config struct {
	Addr        string // где слушает шлюз
	FrontendURL string // адрес фронта: только ему разрешены запросы из браузера
	Services    []service
}

// Адрес из переменной окружения или значение по умолчанию. Завершающий слэш отбрасывается.
func fromEnv(name, fallback string) string {
	if value := strings.TrimRight(os.Getenv(name), "/"); value != "" {
		return value
	}
	return fallback
}

func loadConfig() config {
	return config{
		Addr:        fromEnv("GATEWAY_ADDR", "127.0.0.1:8080"),
		FrontendURL: fromEnv("FRONTEND_URL", "http://localhost:3000"),
		Services: []service{
			{name: "storage", url: fromEnv("STORAGE_SERVICE_URL", "http://127.0.0.1:8002"), healthPath: "/health"},
			{name: "backend", url: fromEnv("BACKEND_API_URL", "http://127.0.0.1:8000"), healthPath: "/api/health"},
			{name: "ingestion", url: fromEnv("INGESTION_SERVICE_URL", "http://127.0.0.1:8003"), healthPath: "/health"},
		},
	}
}
