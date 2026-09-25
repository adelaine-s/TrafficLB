package main

import (
	"fmt"
	"net/http"
)

func main() {
	resp, err := http.Get("http://localhost:8090/health")

	if err != nil {
		panic(err)
	}

	fmt.Println("Response status: ", resp.Status)
	fmt.Println("Response message: ", resp)
}