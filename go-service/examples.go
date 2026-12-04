package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type exampleInfo struct {
	Name  string `json:"name"`
	Title string `json:"title"`
}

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
