package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"time"
)

var fileImportHTTPClient = &http.Client{Timeout: 2 * time.Minute}

type fileImportResult struct {
	Table      string             `json:"table"`
	Mapping    map[string]string  `json:"mapping"`
	Confidence map[string]float64 `json:"confidence"`
}

// parseFile передаёт файл сервису чтения и возвращает таблицу для создания сессии.
func parseFile(ctx context.Context, serviceURL, name string, data []byte) (fileImportResult, int, string) {
	var empty fileImportResult
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("file", name)
	if err != nil {
		return empty, http.StatusBadGateway, "Не удалось подготовить файл"
	}
	if _, err = part.Write(data); err != nil {
		return empty, http.StatusBadGateway, "Не удалось подготовить файл"
	}
	if err = form.Close(); err != nil {
		return empty, http.StatusBadGateway, "Не удалось подготовить файл"
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, serviceURL+"/parse", &body)
	if err != nil {
		return empty, http.StatusBadGateway, "Не удалось обратиться к сервису загрузки"
	}
	request.Header.Set("Content-Type", form.FormDataContentType())
	response, err := fileImportHTTPClient.Do(request)
	if err != nil {
		return empty, http.StatusBadGateway, "Сервис загрузки недоступен"
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		var failure struct {
			Detail string `json:"detail"`
		}
		_ = json.NewDecoder(io.LimitReader(response.Body, 4096)).Decode(&failure)
		if (response.StatusCode == http.StatusBadRequest || response.StatusCode == http.StatusRequestEntityTooLarge) && failure.Detail != "" {
			return empty, response.StatusCode, failure.Detail
		}
		return empty, http.StatusBadGateway, "Не удалось прочитать файл в сервисе загрузки"
	}
	var result fileImportResult
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil || result.Table == "" || result.Mapping == nil || result.Confidence == nil {
		return empty, http.StatusBadGateway, "Сервис загрузки вернул неверный ответ"
	}
	return result, http.StatusOK, ""
}
