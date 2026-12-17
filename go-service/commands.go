package main

import (
	"errors"
	"io"
	"net/http"
)

func (worker *pythonWorker) command(action string, requiresSession bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionID := r.Header.Get("X-Session-Id")
		if requiresSession && sessionID == "" {
			writeAPIError(w, http.StatusUnprocessableEntity, "Нужен заголовок X-Session-Id")
			return
		}

		var body string
		if action == "settings" {
			raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 20*1024*1024))
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				writeAPIError(w, http.StatusRequestEntityTooLarge, "Настройки слишком большие")
				return
			}
			if err != nil {
				writeAPIError(w, http.StatusBadRequest, "Не удалось прочитать настройки")
				return
			}
			body = string(raw)
		}

		params := r.URL.Query()
		query := make(map[string]string, len(params))
		for key, values := range params {
			query[key] = values[len(values)-1]
		}
		worker.writeSessionResponse(w, workerCommand{
			Action: action, SessionID: sessionID, Query: query, Body: body,
		})
	}
}
