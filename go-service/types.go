package main

import "encoding/json"

type exampleInfo struct {
	Name  string `json:"name"`
	Title string `json:"title"`
}

type workerCommand struct {
	Action string `json:"action"`
	Name   string `json:"name"`
}

type workerReply struct {
	Result json.RawMessage `json:"result"`
	Error  string          `json:"error"`
}
