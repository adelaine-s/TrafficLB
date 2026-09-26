package workerpool

import "net/http"

type Workerpool struct {
	minWorkers int32
	maxWorkers int32
	activeWorker int32
}

type Job struct {
	w http.ResponseWriter 
	r *http.Request
}

//start


//run


//scale up


//stop