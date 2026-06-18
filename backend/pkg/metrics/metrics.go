package metrics

import "github.com/prometheus/client_golang/prometheus"

// RequestDuration measures the latency of each HTTP request as a histogram.
var RequestDuration *prometheus.HistogramVec

// RequestsTotal counts the total number of HTTP requests served.
var RequestsTotal *prometheus.CounterVec

// InFlight tracks the number of HTTP requests currently being processed.
var InFlight *prometheus.GaugeVec

// Init creates and registers all Prometheus collectors into the default registry.
// It must be called exactly once at startup, before any HTTP request is served.
// It panics on duplicate registration (prometheus.MustRegister behaviour).
func Init() {
	RequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "sneakfeet",
			Name:      "http_request_duration_seconds",
			Help:      "Histogram of HTTP request latency in seconds.",
			Buckets:   []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
		},
		[]string{"method", "path", "status_code"},
	)

	RequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "sneakfeet",
			Name:      "http_requests_total",
			Help:      "Total number of HTTP requests processed.",
		},
		[]string{"method", "path", "status_code"},
	)

	InFlight = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: "sneakfeet",
			Name:      "http_requests_in_flight",
			Help:      "Current number of HTTP requests being processed.",
		},
		[]string{"method", "path"},
	)

	prometheus.MustRegister(RequestDuration, RequestsTotal, InFlight)
}
