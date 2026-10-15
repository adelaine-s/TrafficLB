package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"sync"
	"time"
)

type Job struct {
	w http.ResponseWriter
    r *http.Request
	complete chan struct{}
}

type LoadBalancer struct {
	jobs chan Job
	Servers map[string]*ServerMetadata
	mu sync.RWMutex
}

type ServerMetadata struct {
	operational bool
	currentLoad float64
	maxLoad float64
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

func (lb *LoadBalancer) handleRequest(w http.ResponseWriter, r *http.Request) {
	job := Job{w: w, r: r}
	lb.jobs <- job 
	<- job.complete
}

func (lb *LoadBalancer) worker() {
	for job := range lb.jobs {
		lb.processRequest(job)
	}
}

// processs request
func (lb *LoadBalancer) processRequest(job Job) {
	defer close(job.complete)
	
	// proxy request + retries
	for retries := 3; retries > 0; retries-- {
		destination := lb.chooseServer()

		if destination == "" {
			fmt.Printf("No servers available, will retry")
			continue
		}

		url, err := url.Parse("http://" + destination)
		if err != nil {
			fmt.Printf("There is an error during request processing")
			continue
		}

		proxy := httputil.NewSingleHostReverseProxy(url)
		proxy.ServeHTTP(job.w, job.r)
		return
	}
	fmt.Printf("Reached retry limit, request dropped")
	http.Error(job.w, "request dropped", http.StatusServiceUnavailable)
} 

// routing algorithm (least connections) 
func (lb *LoadBalancer) chooseServer() string {

	addrBest := ""
	bestLoad := math.MaxFloat64

	for addr, info := range lb.Servers {
		if !info.operational { continue; }
		if info.currentLoad == info.maxLoad { continue; }

		calcLoad := float64(info.currentLoad)/float64(info.maxLoad)
		if calcLoad < bestLoad {
			addrBest = addr
			bestLoad = calcLoad
		}	

		fmt.Printf("%s status: %v, server load: %f/%f = %f", addr, info.operational, info.currentLoad, info.maxLoad, calcLoad)
	}
	if addrBest == "" {
		fmt.Println("No server selected")
	}
	return addrBest
}


// poll server health and load
func (lb *LoadBalancer) pollServerHealth() {
	for{
		for addr, _ := range lb.Servers{
			url := fmt.Sprintf(`http://%s/health`, addr)
            res, err := http.Get(url)

			if err != nil {
				fmt.Printf("Failed to reach server %s: %v", addr, err); continue
			}
			
			lb.mu.RLock()
			if res.StatusCode == http.StatusServiceUnavailable {
				lb.Servers[addr].operational = false
			}
			lb.Servers[addr].operational = true
			lb.mu.RUnlock()
		}
		time.Sleep(500*time.Millisecond)
	}
}

func (lb *LoadBalancer) pollServerLoad() {
	for {
		for addr := range lb.Servers {
			url := fmt.Sprintf(`http://%s/queuestat`, addr)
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
			lb.Servers[addr].currentLoad = status["CurrentRequest"].(float64)
			lb.Servers[addr].maxLoad = status["MaxInQueue"].(float64)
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
	mux.HandleFunc("/", lb.handleRequest)

	go lb.pollServerHealth()
	go lb.pollServerLoad()

	err := http.ListenAndServe(":8090", mux)
	
	if err != nil {
		log.Fatalln("Server failed to start: ", err)
	}
	log.Println("Starting development server on port :8090")
}