package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"
)

const serviceHealthTimeout = 2 * time.Second

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{"status": "ok"}); err != nil {
		log.Printf("Writing health response: %v", err)
	}
}

// servicesHealth спрашивает все сервисы разом и отвечает, жив ли каждый. Шлюз считает себя
// здоровым, только когда здоровы все. Python запускается при первом обращении.
func servicesHealth(list []service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), serviceHealthTimeout)
		defer cancel()

		// Каждый статус пишется в свою ячейку - блокировка не нужна
		statuses := make([]string, len(list))
		var pending sync.WaitGroup
		for i, s := range list {
			pending.Add(1)
			go func() {
				defer pending.Done()
				statuses[i] = serviceHealth(ctx, s)
			}()
		}
		pending.Wait()

		report := map[string]string{"gateway": "ok"}
		status := http.StatusOK
		for i, s := range list {
			report[s.name] = statuses[i]
			if statuses[i] != "ok" {
				status = http.StatusServiceUnavailable
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(report); err != nil {
			log.Printf("Writing services health: %v", err)
		}
	}
}

func serviceHealth(ctx context.Context, s service) string {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url+s.healthPath, nil)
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
