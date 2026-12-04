package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"slices"

	"github.com/go-chi/chi/v5"
)

var demoExamples = []exampleInfo{
	{Name: "shop.xlsx", Title: "Магазин: пиво, вода, снеки, хлеб - 2 года"},
	{Name: "cafe.csv", Title: "Кафе: кофе, десерты, обеды - 2 года"},
	{Name: "salon.xlsx", Title: "Салон красоты: стрижки, маникюр - 1 год"},
}

func examples(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(demoExamples)
	if err != nil {
		log.Printf("Writing examples response: %v", err)
	}
}

func (worker *pythonWorker) openExample(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	known := slices.ContainsFunc(demoExamples, func(example exampleInfo) bool {
		return example.Name == name
	})
	if !known {
		writeExampleError(w, http.StatusNotFound, fmt.Sprintf("Нет примера «%s»", name))
		return
	}

	reply, err := worker.call(workerCommand{Action: "open_example", Name: name})
	if err != nil {
		log.Printf("Calling Python worker: %v", err)
		writeExampleError(w, http.StatusBadGateway, "Python недоступен")
		return
	}
	if reply.Error != "" {
		writeExampleError(w, http.StatusInternalServerError, reply.Error)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if _, err := w.Write(reply.Result); err != nil {
		log.Printf("Writing open example response: %v", err)
	}
}

func writeExampleError(w http.ResponseWriter, status int, detail string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(map[string]string{"detail": detail}); err != nil {
		log.Printf("Writing example error: %v", err)
	}
}
