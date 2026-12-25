package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

var client = &http.Client{Timeout: 30 * time.Second}

type datasetInput struct {
	FileName   string             `json:"file_name"`
	Table      string             `json:"table"`
	Mapping    map[string]string  `json:"mapping"`
	Confidence map[string]float64 `json:"confidence"`
}

type datasetCreated struct {
	DatasetID string `json:"dataset_id"`
}

// Save keeps the imported table in the local SQLite-backed storage service.
func Save(ctx context.Context, baseURL, name, table string, mapping map[string]string, confidence map[string]float64) (string, error) {
	body, err := json.Marshal(datasetInput{
		FileName: name, Table: table, Mapping: mapping, Confidence: confidence,
	})
	if err != nil {
		return "", err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/datasets", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := client.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		return "", errors.New("storage service returned an unexpected status")
	}
	var created datasetCreated
	if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
		return "", err
	}
	if created.DatasetID == "" {
		return "", errors.New("storage service returned an empty dataset ID")
	}
	return created.DatasetID, nil
}
