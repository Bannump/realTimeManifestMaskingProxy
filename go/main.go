package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}
	http.HandleFunc("/stream/", handleStreamRequest)
	http.HandleFunc("/metrics", serveMetrics)
	log.Printf("Orchestrator listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
