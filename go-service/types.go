package main

import "encoding/json"

type exampleInfo struct {
	Name  string `json:"name"`
	Title string `json:"title"`
}

type workerCommand struct {
	Action     string             `json:"action"`
	Name       string             `json:"name,omitempty"`
	SessionID  string             `json:"session_id,omitempty"`
	Mapping    map[string]string  `json:"mapping"`
	Confidence map[string]float64 `json:"confidence,omitempty"`
	Query      map[string]string  `json:"query,omitempty"`
	Body       string             `json:"body,omitempty"`
}

type workerReply struct {
	Result json.RawMessage `json:"result"`
	Error  string          `json:"error"`
	Code   string          `json:"code"`
	Status int             `json:"status"`
}

type mappingRequest struct {
	Mapping map[string]*string `json:"mapping"`
}
