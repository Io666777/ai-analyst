package main

import (
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
)

const maxUploadBytes = 20 * 1024 * 1024

func (worker *pythonWorker) upload(w http.ResponseWriter, r *http.Request, serviceURL string) {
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
	result, status, message := parseFile(r.Context(), serviceURL, header.Filename, data)
	if status != http.StatusOK {
		writeAPIError(w, status, message)
		return
	}
	worker.writeSessionResponse(w, workerCommand{
		Action: "upload_table", Name: header.Filename, Body: result.Table,
		Mapping: result.Mapping, Confidence: result.Confidence,
	})
}
