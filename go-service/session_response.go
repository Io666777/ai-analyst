package main

import (
	"log"
	"net/http"
)

func (worker *pythonWorker) writeSessionResponse(w http.ResponseWriter, command workerCommand) {
	reply, err := worker.call(command)
	if err != nil {
		log.Printf("Calling Python worker: %v", err)
		writeAPIError(w, http.StatusBadGateway, "Python недоступен")
		return
	}
	if reply.Error != "" {
		switch reply.Code {
		case "session-expired":
			w.Header().Set("X-Error-Code", reply.Code)
			writeAPIError(w, http.StatusNotFound, reply.Error)
		case "session-not-prepared":
			writeAPIError(w, http.StatusConflict, reply.Error)
		case "invalid-input":
			writeAPIError(w, http.StatusBadRequest, reply.Error)
		default:
			status := reply.Status
			if status < 400 || status > 599 {
				status = http.StatusInternalServerError
			}
			writeAPIError(w, status, reply.Error)
		}
		return
	}

	if command.Action == "delete_session" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if _, err := w.Write(reply.Result); err != nil {
		log.Printf("Writing %s response: %v", command.Action, err)
	}
}
