package main

import (
	"log"
	"net/http"
)

func main() {
	addr := "127.0.0.1:8080"
	log.Printf("Listening on http://%s", addr)
	log.Fatal(http.ListenAndServe(addr, newRouter(loadConfig())))
}
