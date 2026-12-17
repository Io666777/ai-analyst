package main

import "net/http"

func (worker *pythonWorker) overview(w http.ResponseWriter, r *http.Request) {
	sessionID := r.Header.Get("X-Session-Id")
	if sessionID == "" {
		writeAPIError(w, http.StatusUnprocessableEntity, "Нужен заголовок X-Session-Id")
		return
	}

	worker.writeSessionResponse(w, workerCommand{Action: "overview", SessionID: sessionID})
}
