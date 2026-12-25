package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

const serviceHealthTimeout = 2 * time.Second

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	response := map[string]string{"status": "ok"}
	err := json.NewEncoder(w).Encode(response)
	if err != nil {
		log.Printf("Writing health response: %v", err)
	}
}

// servicesHealth проверяет зависимости. Python запускается при первом обращении.
func servicesHealth(importURL, storageURL, backendURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), serviceHealthTimeout)
		defer cancel()

		importStatus := importHealth(ctx, importURL)
		storageStatus := importHealth(ctx, storageURL)
		backendStatus := backendHealth(ctx, backendURL)

		status := http.StatusOK
		if backendStatus != "ok" || importStatus != "ok" || storageStatus != "ok" {
			status = http.StatusServiceUnavailable
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(map[string]string{
			"gateway": "ok", "backend": backendStatus, "file_import": importStatus, "storage": storageStatus,
		}); err != nil {
			log.Printf("Writing services health: %v", err)
		}
	}
}

func backendHealth(ctx context.Context, backendURL string) string {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, backendURL+"/api/health", nil)
	if err != nil {
		return "unavailable"
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		if ctx.Err() != nil {
			return "timeout"
		}
		return "unavailable"
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "unavailable"
	}
	return "ok"
}

func importHealth(ctx context.Context, importURL string) string {
	if importURL == "" {
		return "disabled"
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, importURL+"/health", nil)
	if err != nil {
		return "unavailable"
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		if ctx.Err() != nil {
			return "timeout"
		}
		return "unavailable"
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "unavailable"
	}
	return "ok"
}
