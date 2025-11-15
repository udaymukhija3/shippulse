package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// HTTP metrics
	HTTPRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "endpoint", "status"},
	)

	HTTPRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "endpoint"},
	)

	// gRPC metrics
	GRPCRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "grpc_requests_total",
			Help: "Total number of gRPC requests",
		},
		[]string{"method", "status"},
	)

	GRPCRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "grpc_request_duration_seconds",
			Help:    "gRPC request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method"},
	)

	// Shipment metrics
	ShipmentsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "shipments_total",
			Help: "Total number of shipments",
		},
		[]string{"status"},
	)

	ShipmentsUpdated = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "shipments_updated_total",
			Help: "Total number of shipment updates",
		},
	)

	ShipmentsCreated = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "shipments_created_total",
			Help: "Total number of shipments created",
		},
	)

	ShipmentDelays = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "shipment_delays_total",
			Help: "Total number of shipment delays detected (no updates > 2 hours)",
		},
	)

	// WebSocket metrics
	WebSocketConnectionsActive = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "websocket_connections_active",
			Help: "Number of active WebSocket connections",
		},
	)

	WebSocketMessagesTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "websocket_messages_total",
			Help: "Total number of WebSocket messages sent",
		},
	)

	// Cache metrics
	CacheHits = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "cache_hits_total",
			Help: "Total number of cache hits",
		},
	)

	CacheMisses = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "cache_misses_total",
			Help: "Total number of cache misses",
		},
	)

	// Database metrics
	DatabaseQueriesTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "database_queries_total",
			Help: "Total number of database queries",
		},
		[]string{"operation"},
	)

	DatabaseQueryDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "database_query_duration_seconds",
			Help:    "Database query duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"operation"},
	)

	// Authentication metrics
	AuthAttemptsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "auth_attempts_total",
			Help: "Total number of authentication attempts",
		},
		[]string{"status"},
	)
)

// RecordHTTPRequest records an HTTP request metric
func RecordHTTPRequest(method, endpoint, status string, duration float64) {
	HTTPRequestsTotal.WithLabelValues(method, endpoint, status).Inc()
	HTTPRequestDuration.WithLabelValues(method, endpoint).Observe(duration)
}

// RecordGRPCRequest records a gRPC request metric
func RecordGRPCRequest(method, status string, duration float64) {
	GRPCRequestsTotal.WithLabelValues(method, status).Inc()
	GRPCRequestDuration.WithLabelValues(method).Observe(duration)
}

// RecordShipmentCreated increments the shipments created counter
func RecordShipmentCreated(status string) {
	ShipmentsCreated.Inc()
	ShipmentsTotal.WithLabelValues(status).Inc()
}

// RecordShipmentUpdated increments the shipments updated counter
func RecordShipmentUpdated() {
	ShipmentsUpdated.Inc()
}

// RecordShipmentDelay increments the shipment delays counter
func RecordShipmentDelay() {
	ShipmentDelays.Inc()
}

// RecordWebSocketConnection updates the active WebSocket connections gauge
func RecordWebSocketConnection(delta float64) {
	WebSocketConnectionsActive.Add(delta)
}

// RecordWebSocketMessage increments the WebSocket messages counter
func RecordWebSocketMessage() {
	WebSocketMessagesTotal.Inc()
}

// RecordCacheHit increments the cache hits counter
func RecordCacheHit() {
	CacheHits.Inc()
}

// RecordCacheMiss increments the cache misses counter
func RecordCacheMiss() {
	CacheMisses.Inc()
}

// RecordDatabaseQuery records a database query metric
func RecordDatabaseQuery(operation string, duration float64) {
	DatabaseQueriesTotal.WithLabelValues(operation).Inc()
	DatabaseQueryDuration.WithLabelValues(operation).Observe(duration)
}

// RecordAuthAttempt records an authentication attempt
func RecordAuthAttempt(status string) {
	AuthAttemptsTotal.WithLabelValues(status).Inc()
}
