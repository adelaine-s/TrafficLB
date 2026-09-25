package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"
)

type Server struct {
	RequestQueue chan struct{}
	MaxRequest int
	CurrentRequest int
	isAlive bool;
	mu sync.RWMutex; //lock for concurrent data accesing
}

func handleHealthCheck(w http.ResponseWriter, req *http.Request) {
	fmt.Println(w, "Server is active!!")
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", handleHealthCheck)
	log.Println("Starting development server on port :8090")
	err := http.ListenAndServe(":8090", mux)

	if err != nil {
		log.Fatalf("server failed to start: %v", err)
	}
}