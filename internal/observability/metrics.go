package observability

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

type Metrics struct {
	Registry *prometheus.Registry

	HTTPRequests  *prometheus.CounterVec
	HTTPDuration  *prometheus.HistogramVec
	HTTPInFlight  prometheus.Gauge
	PayloadsTotal *prometheus.CounterVec
	ProcDuration  *prometheus.HistogramVec
	QueueDepth    prometheus.Gauge
	JobsTotal     *prometheus.CounterVec
}

func NewMetrics() *Metrics {
	reg := prometheus.NewRegistry()
	reg.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	m := &Metrics{
		Registry: reg,
		HTTPRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total HTTP requests processed, by method, route and status.",
		}, []string{"method", "route", "status"}),
		HTTPDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request latency in seconds.",
			Buckets: prometheus.DefBuckets,
		}, []string{"method", "route", "status"}),
		HTTPInFlight: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "http_requests_in_flight",
			Help: "Number of HTTP requests currently being served.",
		}),
		PayloadsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "payloads_submitted_total",
			Help: "Total payloads accepted for processing, by kind.",
		}, []string{"kind"}),
		ProcDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "payload_processing_duration_seconds",
			Help:    "Time spent in the (mock) external processor, by kind and outcome.",
			Buckets: prometheus.ExponentialBuckets(0.05, 2, 8),
		}, []string{"kind", "outcome"}),
		QueueDepth: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "worker_queue_depth",
			Help: "Number of jobs currently waiting in the worker queue.",
		}),
		JobsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "jobs_total",
			Help: "Total jobs by terminal status.",
		}, []string{"status"}),
	}

	reg.MustRegister(
		m.HTTPRequests, m.HTTPDuration, m.HTTPInFlight,
		m.PayloadsTotal, m.ProcDuration, m.QueueDepth, m.JobsTotal,
	)
	return m
}
