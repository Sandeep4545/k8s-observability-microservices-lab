package main

import (
	"log"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	requests = prometheus.NewCounterVec(
		prometheus.CounterOpts{Name: "proxy_requests_total"},
		[]string{"vendor", "pod", "destination"},
	)
	egress = prometheus.NewCounterVec(
		prometheus.CounterOpts{Name: "proxy_egress_bytes_total"},
		[]string{"vendor", "pod"},
	)
)

func init() { prometheus.MustRegister(requests, egress) }

func main() {
	// stub: real code uses eBPF + conntrack
	go func() {
		for {
			requests.WithLabelValues("vendor-a", "crawler-xyz", "httpbin.org").Inc()
			egress.WithLabelValues("vendor-a", "crawler-xyz").Add(1024)
			time.Sleep(2 * time.Second)
		}
	}()

	http.Handle("/metrics", promhttp.Handler())
	log.Fatal(http.ListenAndServe(":8080", nil))
}
