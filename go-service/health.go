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
func servicesHealth(worker *pythonWorker, importURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), serviceHealthTimeout)
		defer cancel()

		python := make(chan string, 1)
		go func() { python <- pythonHealth(ctx, worker) }()
		importStatus := importHealth(ctx, importURL)
		pythonStatus := <-python

		status := http.StatusOK
		if pythonStatus != "ok" || (importStatus != "ok" && importStatus != "disabled") {
			status = http.StatusServiceUnavailable
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(map[string]string{
			"gateway": "ok", "python": pythonStatus, "file_import": importStatus,
		}); err != nil {
			log.Printf("Writing services health: %v", err)
		}
	}
}

func pythonHealth(ctx context.Context, worker *pythonWorker) string {
	if !worker.probeMu.TryLock() {
		return "busy"
	}
	result := make(chan bool, 1)
	go func() {
		defer worker.probeMu.Unlock()
		reply, err := worker.call(workerCommand{Action: "ping"})
		result <- err == nil && reply.Error == "" && len(reply.Result) > 0
	}()
	select {
	case ok := <-result:
		if ok {
			return "ok"
		}
		return "unavailable"
	case <-ctx.Done():
		return "timeout"
	}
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
