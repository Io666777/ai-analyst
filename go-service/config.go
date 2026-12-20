package main

import (
	"os"
	"strings"
)

type config struct {
	FileImportURL string
}

func loadConfig() config {
	url := strings.TrimRight(os.Getenv("FILE_IMPORT_SERVICE_URL"), "/")
	if url == "" {
		url = "http://127.0.0.1:8001"
	}
	return config{FileImportURL: url}
}
