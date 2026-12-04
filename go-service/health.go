package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func pythonHealth(w http.ResponseWriter, r *http.Request) {
	request, err := http.NewRequestWithContext(
		r.Context(), http.MethodGet, "http://127.0.0.1:8000/api/health", nil,
	)
	if err != nil {
		log.Printf("Creating Python health request: %v", err)
		http.Error(w, "Could not create Python health request", http.StatusInternalServerError)
		return
	}

	response, err := pythonClient.Do(request)
	if err != nil {
		log.Printf("Checking Python health: %v", err)
		http.Error(w, "Python API is unavailable", http.StatusBadGateway)
		return
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		http.Error(w, "Python API health check failed", http.StatusBadGateway)
		return
	}

	health(w, r)
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	response := map[string]string{"status": "ok"}
	err := json.NewEncoder(w).Encode(response)
	if err != nil {
		log.Printf("Writing health response: %v", err)
	}
}
