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

func (worker *pythonWorker) openExample(w http.ResponseWriter, r *http.Request, serviceURL string) {
	name := chi.URLParam(r, "name")
	known := slices.ContainsFunc(demoExamples, func(example exampleInfo) bool {
		return example.Name == name
	})
	if !known {
		writeAPIError(w, http.StatusNotFound, fmt.Sprintf("Нет примера «%s»", name))
		return
	}
	reply, err := worker.call(workerCommand{Action: "example_file", Name: name})
	if err != nil || reply.Error != "" {
		writeAPIError(w, http.StatusBadGateway, "Не удалось открыть пример в Python")
		return
	}
	var example struct {
		Data    []byte            `json:"data"`
		Mapping map[string]string `json:"mapping"`
	}
	if err := json.Unmarshal(reply.Result, &example); err != nil || len(example.Data) == 0 || example.Mapping == nil {
		writeAPIError(w, http.StatusBadGateway, "Python вернул неверный пример")
		return
	}
	result, status, message := parseFile(r.Context(), serviceURL, name, example.Data)
	if status != http.StatusOK {
		writeAPIError(w, status, message)
		return
	}
	// У примеров есть эталонная разметка, сохраняем её при открытии.
	worker.writeSessionResponse(w, workerCommand{
		Action: "upload_table", Name: name, Body: result.Table, Mapping: example.Mapping,
	})
}

func writeAPIError(w http.ResponseWriter, status int, detail string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(map[string]string{"detail": detail}); err != nil {
		log.Printf("Writing API error: %v", err)
	}
}
