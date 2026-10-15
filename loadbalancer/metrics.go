package main

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var requestsTotal = promauto.NewCounterVec(
	prometheus.CounterOpts{
		Name: "lb_requests_total",
		Help: "Request forwarded by the load balancer",
	},
	[]string{"backend"},
)

var backendLoad = promauto.NewGaugeVec(
	prometheus.GaugeOpts{
		Name: "lb_backend_current_load",
		Help: "Current load reported by each backend",
	},
	[]string{"backend"},
)

var requestsReceived = promauto.NewCounter(prometheus.CounterOpts{
    Name: "lb_requests_received_total",
    Help: "All requests received by the load balancer",
})