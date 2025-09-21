package observability

import (
	"fmt"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Metrics exposes Prometheus collectors and helpers.
type Metrics struct {
	enabled       bool
	Registry      *prometheus.Registry
	requests      *prometheus.CounterVec
	revealTotal   prometheus.Counter
	revealDenied  prometheus.Counter
	expiringGauge *prometheus.GaugeVec
	dbLatency     *prometheus.HistogramVec
}

// NewMetrics creates metrics registry. Disabled metrics return no-ops.
func NewMetrics(enabled bool) *Metrics {
	m := &Metrics{enabled: enabled}
	if !enabled {
		return m
	}
	reg := prometheus.NewRegistry()
	m.Registry = reg

	m.requests = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "requests_total",
		Help: "Total HTTP requests",
	}, []string{"route", "status"})

	m.revealTotal = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "reveal_total",
		Help: "Successful credential reveal operations",
	})

	m.revealDenied = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "reveal_denied_total",
		Help: "Denied credential reveal operations",
	})

	m.expiringGauge = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "credentials_expiring_total",
		Help: "Credentials expiring soon grouped by window",
	}, []string{"window"})

	m.dbLatency = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "db_latency_seconds",
		Help:    "Database operation latency",
		Buckets: prometheus.DefBuckets,
	}, []string{"operation"})

	reg.MustRegister(m.requests, m.revealTotal, m.revealDenied, m.expiringGauge, m.dbLatency)
	return m
}

// Handler exposes Prometheus handler when enabled.
func (m *Metrics) Handler() http.Handler {
	if !m.enabled || m.Registry == nil {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		})
	}
	return promhttp.HandlerFor(m.Registry, promhttp.HandlerOpts{})
}

// RecordRequest increments request counter.
func (m *Metrics) RecordRequest(route string, status int) {
	if !m.enabled {
		return
	}
	m.requests.WithLabelValues(route, fmt.Sprint(status)).Inc()
}

// ObserveDB measures DB latency.
func (m *Metrics) ObserveDB(operation string, duration time.Duration) {
	if !m.enabled {
		return
	}
	m.dbLatency.WithLabelValues(operation).Observe(duration.Seconds())
}

// IncReveal increments reveal counters.
func (m *Metrics) IncReveal(allowed bool) {
	if !m.enabled {
		return
	}
	if allowed {
		m.revealTotal.Inc()
	} else {
		m.revealDenied.Inc()
	}
}

// SetExpiring updates gauge values for windows.
func (m *Metrics) SetExpiring(window string, count float64) {
	if !m.enabled {
		return
	}
	m.expiringGauge.WithLabelValues(window).Set(count)
}

// Enabled returns whether metrics are active.
func (m *Metrics) Enabled() bool {
	return m != nil && m.enabled
}
