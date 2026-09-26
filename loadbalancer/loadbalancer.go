package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
)

type LoadBalancer struct {
	Servers map[string]*ServerMetadata
	mu sync.RWMutex
}

type ServerMetadata struct {
	Operational bool
	CurrentLoad int32
	MaxLoad int32
}

//POST /server
func (lb *LoadBalancer) handleRegisterServer(w http.ResponseWriter, r *http.Request) {
	var body map[string]string 

	err := json.NewDecoder(r.Body).Decode(&body);

	if err != nil {
		http.Error(w, "Unable to parse request body", http.StatusBadRequest); return
	}

	if body["address"] == "" {
		http.Error(w, "Address is not available", http.StatusBadRequest); return
	}
	
	lb.mu.Lock()
	defer lb.mu.Unlock()

	lb.Servers[body["address"]] = &ServerMetadata{}

	log.Println("Added server: ", body["address"])
	w.WriteHeader(http.StatusCreated)
}

//DELETE /server
func (lb *LoadBalancer) handleDeregisterServer(w http.ResponseWriter, r *http.Request){
	var body map[string]string

	err := json.NewDecoder(r.Body).Decode(&body)

	if err != nil {
		http.Error(w, "Unable to parse request body", http.StatusBadRequest); return
	}

	if body["address"] == "" {
		http.Error(w, "Address is not available", http.StatusBadRequest); return
	}

	lb.mu.Lock()
	defer lb.mu.Unlock()

	delete(lb.Servers, body["address"])

	log.Println("Removed server: ", body["address"])
	w.WriteHeader(http.StatusOK)
}

//TODO: 
// processs request
// proxy request
// routing algorithm (least connections)
// poll server health and load


func SetupLoadBalancer() {
	mux := http.NewServeMux()

	lb := &LoadBalancer{
		Servers: map[string]*ServerMetadata{},
	}

	//handle routes
	mux.HandleFunc("POST /server", lb.handleRegisterServer)
	mux.HandleFunc("DELETE /server", lb.handleDeregisterServer)

	err := http.ListenAndServe(":8090", mux)
	
	if err != nil {
		log.Fatalln("Server failed to start: ", err)
	}
	log.Println("Starting development server on port :8090")
}