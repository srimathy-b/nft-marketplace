package metrics

import (
	"net/http"
	"time"

	"gorm.io/gorm"

	"github.com/labstack/echo/v4"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	// HTTP request count
	httpRequestsTotal = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
	)

	// HTTP request duration in seconds
	httpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests in seconds",
			Buckets: prometheus.DefBuckets, // Default buckets: [0.005, 0.01, 0.025, ..., 10]
		},
		[]string{"method", "path"},
	)

	// HTTP error count
	httpErrorsTotal = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "http_errors_total",
			Help: "Total number of HTTP errors",
		},
	)

	// DB query duration in seconds
	dbQueryDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "db_query_duration_seconds",
			Help:    "Duration of database queries in seconds",
			Buckets: prometheus.ExponentialBuckets(0.0005, 2, 15), // From 0.5ms up to ~16s
		},
		[]string{"operation", "table"},
	)
)

func init() {
	prometheus.MustRegister(httpRequestsTotal)
	prometheus.MustRegister(httpRequestDuration)
	prometheus.MustRegister(httpErrorsTotal)
	prometheus.MustRegister(dbQueryDuration)
}

// StartPrometheusServer - Exposes the /metrics endpoint for Prometheus to scrape
func StartPrometheusServer(port string, e *echo.Echo) {
	http.Handle("/metrics", promhttp.Handler())

	go func() {
		if err := http.ListenAndServe(":"+port, nil); err != nil {
			e.Logger.Error("Prometheus server error:", err)
		}
	}()
}

// PrometheusMiddleware -  Middleware to collect HTTP metrics for all API requests
func PrometheusMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		start := time.Now()
		err := next(c)
		duration := time.Since(start)

		method := c.Request().Method
		path := c.Path()
		if path == "" {
			path = "unmatched"
		}
		statusCode := c.Response().Status

		httpRequestsTotal.Inc()
		httpRequestDuration.WithLabelValues(method, path).Observe(duration.Seconds())

		if err != nil || statusCode >= 400 {
			httpErrorsTotal.Inc()
		}
		return err
	}
}

const startTimeKey = "metrics:start_time"

// Sets start time before DB query
func startTimer(db *gorm.DB) {
	db.InstanceSet(startTimeKey, time.Now())
}

// Records duration after DB operation
func stopTimer(operation string) func(*gorm.DB) {
	return func(db *gorm.DB) {
		val, ok := db.InstanceGet(startTimeKey)
		if !ok {
			return
		}
		startTime, ok := val.(time.Time)
		if !ok {
			return
		}

		elapsed := time.Since(startTime).Seconds()
		table := db.Statement.Table
		if table == "" {
			table = "unknown"
		}

		dbQueryDuration.WithLabelValues(operation, table).Observe(elapsed)
	}
}

// RegisterDBMetrics sets before/after hooks on GORM callbacks to track SELECT, INSERT, UPDATE, DELETE durations
func RegisterDBMetrics(db *gorm.DB) {
	var err error
	err = db.Callback().Query().Before("gorm:query").Register("metrics:before_query", startTimer)
	if err != nil {
		return
	}
	err = db.Callback().Query().After("gorm:after_query").Register("metrics:after_query", stopTimer("SELECT"))
	if err != nil {
		return
	}

	err = db.Callback().Create().Before("gorm:before_create").Register("metrics:before_create", startTimer)
	if err != nil {
		return
	}
	err = db.Callback().Create().After("gorm:after_create").Register("metrics:after_create", stopTimer("INSERT"))
	if err != nil {
		return
	}

	err = db.Callback().Update().Before("gorm:before_update").Register("metrics:before_update", startTimer)
	if err != nil {
		return
	}
	err = db.Callback().Update().After("gorm:after_update").Register("metrics:after_update", stopTimer("UPDATE"))
	if err != nil {
		return
	}

	err = db.Callback().Delete().Before("gorm:before_delete").Register("metrics:before_delete", startTimer)
	if err != nil {
		return
	}
	err = db.Callback().Delete().After("gorm:after_delete").Register("metrics:after_delete", stopTimer("DELETE"))
	if err != nil {
		return
	}
}
