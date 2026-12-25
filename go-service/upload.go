package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/Io666777/ai-analyst/go-service/internal/fileimport"
	"github.com/Io666777/ai-analyst/go-service/internal/storage"
)

const maxUploadBytes = 20 * 1024 * 1024

type openDatasetRequest struct {
	DatasetID string `json:"dataset_id"`
	Name      string `json:"name"`
	fileimport.Result
}

func openImportedDataset(r *http.Request, backendURL, datasetID, name string, result fileimport.Result) (*http.Response, error) {
	body, err := json.Marshal(openDatasetRequest{DatasetID: datasetID, Name: name, Result: result})
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(r.Context(), http.MethodPost, backendURL+"/api/datasets/open", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	if sessionID := r.Header.Get("X-Session-Id"); sessionID != "" {
		request.Header.Set("X-Session-Id", sessionID)
	}
	return http.DefaultClient.Do(request)
}

func uploadFile(w http.ResponseWriter, r *http.Request, serviceURL, storageURL, backendURL string) {
	// Оставляем место для заголовков multipart помимо самого файла.
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes+1024*1024)
	file, header, err := r.FormFile("file")
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			writeAPIError(w, http.StatusRequestEntityTooLarge, "Файл больше 20 МБ")
			return
		}
		writeAPIError(w, http.StatusUnprocessableEntity, "Нужен файл в поле file")
		return
	}
	defer file.Close()

	switch strings.ToLower(filepath.Ext(header.Filename)) {
	case ".csv", ".xlsx", ".xls":
	default:
		writeAPIError(w, http.StatusBadRequest, "Нужен файл Excel (.xlsx, .xls) или CSV")
		return
	}
	if header.Size > maxUploadBytes {
		writeAPIError(w, http.StatusRequestEntityTooLarge, "Файл больше 20 МБ")
		return
	}
	data, err := io.ReadAll(file)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, "Не удалось прочитать файл")
		return
	}
	result, status, message := fileimport.ParseFile(r.Context(), serviceURL, header.Filename, data)
	if status != http.StatusOK {
		writeAPIError(w, status, message)
		return
	}
	datasetID, err := storage.Save(r.Context(), storageURL, header.Filename, result.Table, result.Mapping, result.Confidence)
	if err != nil {
		writeAPIError(w, http.StatusBadGateway, "Не удалось сохранить набор данных")
		return
	}
	response, err := openImportedDataset(r, backendURL, datasetID, header.Filename, result)
	if err != nil {
		writeAPIError(w, http.StatusBadGateway, "Не удалось создать рабочую сессию")
		return
	}
	defer response.Body.Close()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(response.StatusCode)
	_, _ = io.Copy(w, response.Body)
}
