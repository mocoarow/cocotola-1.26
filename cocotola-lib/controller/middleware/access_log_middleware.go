package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// RootPath is excluded from access logs and traces.
const RootPath = "/"

// NewAccessLogMiddleware returns a Gin middleware that logs the method, path, status and latency
// of each request. 4xx is logged at Warn, 5xx at Error and everything else at Info.
// The query string and the bodies are never logged because they may contain personal data.
func NewAccessLogMiddleware(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if path == RootPath {
			c.Next()

			return
		}

		start := time.Now()
		c.Next()
		status := c.Writer.Status()

		logger.LogAttrs(c.Request.Context(), accessLogLevel(status), "access",
			slog.String("method", c.Request.Method),
			slog.String("path", path),
			slog.Int("status", status),
			slog.Duration("latency", time.Since(start)),
		)
	}
}

func accessLogLevel(status int) slog.Level {
	switch {
	case status >= http.StatusInternalServerError:
		return slog.LevelError
	case status >= http.StatusBadRequest:
		return slog.LevelWarn
	default:
		return slog.LevelInfo
	}
}
