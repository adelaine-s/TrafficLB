package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type LoadBalancer struct {
	Servers map[string]*ServerMetadata
	mu sync.RWMutex
}

type ServerMetadata struct {
	operational bool
	currentLoad int32
	maxLoad int32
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


// proxy request + retries


// routing algorithm (least connections) 
func (lb *LoadBalancer) chooseServer() {

}


// poll server health and load
func (lb *LoadBalancer) pollServerHealth() {
	for{
		for s := range lb.Servers{
			url := fmt.Sprintf(`http://%s/health`, s)
            resp, err := http.Get(url)

			if err != nil {
				fmt.Printf("Failed to reach server %s: %v", s, err); continue
			}
			
			lb.mu.RLock()
			if resp.StatusCode == http.StatusServiceUnavailable {
				lb.Servers["address"].operational = false
			}
			lb.Servers["address"].operational = true
			lb.mu.RUnlock()
		}
		time.Sleep(500*time.Millisecond)
	}
}

func (lb *LoadBalancer) pollServerLoad() {
	for {
		for s := range lb.Servers {
			url := fmt.Sprintf(`http://%s/queuestat`, s)
			res, err := http.Get(url)

			if err != nil || res.StatusCode != http.StatusOK {
				fmt.Println("Failed to reach server"); continue
			}

			var status map[string]interface{}
			
			parsed := json.NewDecoder(res.Body).Decode(&status)

			if parsed != nil {
				log.Printf("Failed to parse response, %v", err); continue
			}

			res.Body.Close()

			lb.mu.Lock()
			lb.Servers[s].currentLoad = status["CurrentRequest"].(int32)
			lb.Servers[s].maxLoad = status["MaxInQueue"].(int32)
			lb.mu.Unlock()
		}
		time.Sleep(500*time.Millisecond)
	}
}


func SetupLoadBalancer() {
	mux := http.NewServeMux()

	lb := &LoadBalancer{
		Servers: map[string]*ServerMetadata{},
	}

	//handle routes
	mux.HandleFunc("POST /server", lb.handleRegisterServer)
	mux.HandleFunc("DELETE /server", lb.handleDeregisterServer)

	go lb.pollServerHealth()
	go lb.pollServerLoad()

	err := http.ListenAndServe(":8090", mux)
	
	if err != nil {
		log.Fatalln("Server failed to start: ", err)
	}
	log.Println("Starting development server on port :8090")
}