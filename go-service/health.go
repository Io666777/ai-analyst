package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	response := map[string]string{"status": "ok"}
	err := json.NewEncoder(w).Encode(response)
	if err != nil {
		log.Printf("Writing health response: %v", err)
	}
}
