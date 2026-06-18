package middleware

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"sneakfeet/pkg/metrics"
)

// PrometheusMiddleware returns a Gin HandlerFunc that observes each request
// using the collectors defined in pkg/metrics. It records:
//   - In-flight gauge (incremented before, decremented after the handler)
//   - Request duration histogram (latency in seconds)
//   - Request total counter (by method, path, status_code)
//
// The path label uses c.FullPath() (the route template such as /api/v1/products/:id)
// rather than the raw URL, to prevent high-cardinality label explosion.
// If no route is matched (c.FullPath() == ""), the label falls back to "unknown".
func PrometheusMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Resolve the route template before calling Next so that even for
		// 404s we still get a consistent label. After Next the router has
		// already populated c.FullPath().
		path := c.FullPath()
		if path == "" {
			path = "unknown"
		}
		method := c.Request.Method

		// Track in-flight requests.
		metrics.InFlight.WithLabelValues(method, path).Inc()

		start := time.Now()
		c.Next()
		elapsed := time.Since(start).Seconds()

		// Decrement in-flight after the handler chain completes.
		metrics.InFlight.WithLabelValues(method, path).Dec()

		status := strconv.Itoa(c.Writer.Status())

		metrics.RequestsTotal.WithLabelValues(method, path, status).Inc()
		metrics.RequestDuration.WithLabelValues(method, path, status).Observe(elapsed)
	}
}
