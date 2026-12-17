package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

func (worker *pythonWorker) setMapping(w http.ResponseWriter, r *http.Request) {
	sessionID := r.Header.Get("X-Session-Id")
	if sessionID == "" {
		writeAPIError(w, http.StatusUnprocessableEntity, "Нужен заголовок X-Session-Id")
		return
	}

	const maxMappingBytes = 20 * 1024 * 1024
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxMappingBytes))
	var body mappingRequest
	err := decoder.Decode(&body)
	if err == nil {
		err = decoder.Decode(new(json.RawMessage))
		if err == nil {
			err = errors.New("multiple JSON values")
		} else if err == io.EOF {
			err = nil
		}
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		writeAPIError(w, http.StatusRequestEntityTooLarge, "Разметка слишком большая")
		return
	}
	if err != nil || body.Mapping == nil {
		writeAPIError(w, http.StatusUnprocessableEntity, "Нужен JSON с объектом mapping")
		return
	}

	mapping := make(map[string]string, len(body.Mapping))
	for column, role := range body.Mapping {
		if role == nil {
			writeAPIError(w, http.StatusUnprocessableEntity, "Роль колонки должна быть строкой")
			return
		}
		mapping[column] = *role
	}

	worker.writeSessionResponse(w, workerCommand{Action: "set_mapping", SessionID: sessionID, Mapping: mapping})
}
