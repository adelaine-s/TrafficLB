package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
)

type Server struct {
	RequestQueue chan struct{}
	MaxInQueue int
	CurrentRequest int
	Operational bool
	mu sync.RWMutex //lock for concurrent data accesing
}

//helper function to return server health status
func (s *Server) isOperational() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Operational
}

//GET /health
func (s *Server) handleHealthCheck(w http.ResponseWriter, r *http.Request) {
	if !s.isOperational() {
		http.Error(w, "Server is down", http.StatusServiceUnavailable); return;
	}
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "Server is active!!")

	log.Println(r.Method, r.URL.Path)
}

//GET /queuestat
func (s *Server) handleQueueStatus(w http.ResponseWriter, r *http.Request){
	if !s.isOperational() {
		http.Error(w, "Server is down", http.StatusServiceUnavailable); return;
	}	

	status := map[string]interface{} {
		"total_reqs": s.CurrentRequest,
		"max_reqs": s.MaxInQueue,
		"is_full": s.CurrentRequest >= s.MaxInQueue,
	}

	json.NewEncoder(w).Encode(status)
	w.WriteHeader(http.StatusOK)
	log.Println(r.Method, r.URL.Path)
}

//POST /enqueue
func (s *Server) handleRequestQueue(w http.ResponseWriter, r *http.Request) {
	if !s.isOperational() {
		http.Error(w, "Server is down", http.StatusServiceUnavailable); return;
	}
	
	//check whether request queue is full
	//implements a non blocking semaphore pattern
	select {
	case s.RequestQueue <- struct{}{}:
	default:
		log.Println("Server overloaded")
		http.Error(w, "Server overloaded", http.StatusServiceUnavailable)
		return
	}
	
	s.mu.Lock()
	defer s.mu.Unlock()

	s.CurrentRequest++

	log.Println("Added request to queue")
	w.WriteHeader(http.StatusOK)
	log.Println(r.Method, r.URL.Path)
}

// goroutine to process request in the queue
func (s *Server) processQueue() {
	for {
		<-s.RequestQueue
		s.mu.Lock()
		s.CurrentRequest--
		s.mu.Unlock()

		log.Println("Processing request")
	}
}

//register with the load balancer
func (s *Server) registerWithLb(){
	const port = 3001	//a static variable for now
	_, err := http.Post("http://localhost:8090/server", "application/json", strings.NewReader(`{"address":"localhost:8090"}`))

	if err != nil {
		log.Println("Failed to register with load balancer, error: ", err)
	}

	log.Println("Successfully registered with load balancer on port ", port)
}


//deregister from the load balancer
func (s *Server) deregisterFromLb() {
	const port = 3001	//a static variable for now
	_, err := http.NewRequest("DELETE", "http://localhost:8090/server", strings.NewReader(`{"address":"localhost:8090"}`))

	if err != nil {
		log.Println("Failed to deregister from load balancer, error: ", err)
	}

	log.Println("Successfully deregistered from load balancer on port ", port)
}


func SetupServer() {

	server := &Server{
		RequestQueue: make(chan struct{}, 2),
		MaxInQueue: 2,
		CurrentRequest: 0,
		Operational: true,
	}

	//initialize server
	mux := http.NewServeMux()
	log.Println("Starting development server on port :3001")

	//handler routes
	mux.HandleFunc("/health", server.handleHealthCheck)
	mux.HandleFunc("GET /queuestat", server.handleQueueStatus)
	mux.HandleFunc("GET /enqueue", server.handleRequestQueue)

	go server.processQueue()

	err := http.ListenAndServe(":3001", mux)
	
	if err != nil {
		log.Fatalln("Server failed to start: ", err)
	}
}