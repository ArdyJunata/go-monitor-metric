package middleware

import (
	"bytes"
	"io"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"sneakfeet/pkg/logger"
)

// responseWriter is a custom wrapper to capture the response body and status code
type responseWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	rw.body.Write(b)
	return rw.ResponseWriter.Write(b)
}

func (rw *responseWriter) WriteString(s string) (int, error) {
	rw.body.WriteString(s)
	return rw.ResponseWriter.WriteString(s)
}

// Logger middleware intercepts requests and responses to log details
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		traceID := c.GetHeader("X-Trace-Id")
		if traceID == "" {
			traceID = uuid.NewString()
		}

		// Attach to gin context
		c.Set("trace_id", traceID)

		// Attach to standard request context
		ctx := logger.WithTraceID(c.Request.Context(), traceID)
		c.Request = c.Request.WithContext(ctx)

		// Read and restore body
		var bodyBytes []byte
		if c.Request.Body != nil {
			bodyBytes, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}

		l := logger.FromContext(ctx)
		l.Info("Incoming Request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"host", c.Request.Host,
			"headers", c.Request.Header,
			"body", string(bodyBytes),
		)

		// Wrap the ResponseWriter
		rw := &responseWriter{
			ResponseWriter: c.Writer,
			body:           bytes.NewBufferString(""),
		}
		c.Writer = rw

		c.Next()

		duration := time.Since(start)
		l.Info("Finish Request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"host", c.Request.Host,
			"headers", c.Request.Header,
			"body", string(bodyBytes),
			"response_body", rw.body.String(),
			"status", c.Writer.Status(),
			"duration", duration.String(),
		)
	}
}
