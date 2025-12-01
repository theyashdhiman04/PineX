package telemetry

import (
	"github.com/prometheus/client_golang/prometheus"
)

type Metrics struct {
	ReqTotal   *prometheus.CounterVec
	ReqLatency *prometheus.HistogramVec
	ReqErrors  *prometheus.CounterVec
}

func InitMetrics() *Metrics {
	m := &Metrics{
		ReqTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "gateway_requests_total",
			Help: "Total requests",
		}, []string{"route", "method", "backend"}),
		ReqLatency: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "gateway_request_latency_seconds",
			Help:    "Request latency",
			Buckets: prometheus.DefBuckets,
		}, []string{"route", "method", "backend"}),
		ReqErrors: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "gateway_request_errors_total",
			Help: "Total error responses",
		}, []string{"route", "method", "code", "backend"}),
	}
	prometheus.MustRegister(m.ReqTotal, m.ReqLatency, m.ReqErrors)
	return m
}
