package main

import (
	"os"
	"strings"
)

type config struct {
	FileImportURL string
	StorageURL    string
	BackendURL    string
}

func loadConfig() config {
	url := strings.TrimRight(os.Getenv("FILE_IMPORT_SERVICE_URL"), "/")
	if url == "" {
		url = "http://127.0.0.1:8001"
	}
	storageURL := strings.TrimRight(os.Getenv("STORAGE_SERVICE_URL"), "/")
	if storageURL == "" {
		storageURL = "http://127.0.0.1:8002"
	}
	backendURL := strings.TrimRight(os.Getenv("BACKEND_API_URL"), "/")
	if backendURL == "" {
		backendURL = "http://127.0.0.1:8000"
	}
	return config{FileImportURL: url, StorageURL: storageURL, BackendURL: backendURL}
}
