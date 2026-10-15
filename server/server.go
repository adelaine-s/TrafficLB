package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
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
func registerWithLb(port, lb_port string, server_name, lb_host string) {
	body := fmt.Sprintf(`{"address":"%s:%s"}`, server_name, port)
	url := fmt.Sprintf("http://%s:%s/server", lb_host, lb_port)

	res, err := http.Post(url, "application/json", strings.NewReader(body))

	if err != nil {
		log.Println("Failed to register with load balancer, error: ", err)
	}

	defer res.Body.Close()
	log.Println("Successfully registered with load balancer on port ", lb_port)
}


//deregister from the load balancer
func deregisterFromLb(port, lb_port string, server_name, lb_host string) {
	body := fmt.Sprintf(`{"address":"%s:%s"}`, server_name, port)
	url := fmt.Sprintf("http://%s:%s/server", lb_host, lb_port)

	res, err := http.NewRequest("DELETE", url, strings.NewReader(body))

	if err != nil {
		log.Println("Failed to deregister from load balancer, error: ", err)
	}

	defer res.Body.Close()
	log.Println("Successfully deregistered from load balancer on port ", lb_port)
}

func sigHandler(sigs chan os.Signal, port string, lb_port string,  server_name, lb_host string){
	<-sigs
	fmt.Printf("Exiting from server")
	deregisterFromLb(port, lb_port, server_name, lb_host)
	os.Exit(0)
}

func SetupServer() {
	port := os.Getenv("PORT")
	lb_port := os.Getenv("LB_PORT")
	server_name := os.Getenv("SERVER_NAME")
	lb_host := os.Getenv("LB_HOST")

	server := &Server{
		RequestQueue: make(chan struct{}, 2),
		MaxInQueue: 2,
		CurrentRequest: 0,
		Operational: true,
	}

	registerWithLb(port, lb_port, server_name, lb_host)

	//initialize server
	mux := http.NewServeMux()
	//log.Println("Starting development server on port :3001")

	//handler routes
	mux.HandleFunc("GET /health", server.handleHealthCheck)
	mux.HandleFunc("GET /queuestat", server.handleQueueStatus)
	mux.HandleFunc("GET /enqueue", server.handleRequestQueue)

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT)
	go sigHandler(sigs, port, lb_port, server_name, lb_host)

	go server.processQueue()

	addr := ":" + port 
	err := http.ListenAndServe(addr, mux)
	
	if err != nil {
		log.Fatalln("Server failed to start: ", err)
	}
}