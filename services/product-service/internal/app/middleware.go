package app

import (
	"log/slog"
	"time"

	"product-service/internal/infrastructure/logger"
	"product-service/internal/infrastructure/requestid"

	"github.com/gin-gonic/gin"
)

func LoggingMiddleware(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		duration := time.Since(start)

		requestLog := logger.FromContext(
			c.Request.Context(),
			log,
		)

		requestLog.InfoContext(c.Request.Context(), "HTTP request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"client_ip", c.ClientIP(),
			"status", c.Writer.Status(),
			"duration_ms", duration.Milliseconds(),
		)
	}
}

func RequestIDMiddleware(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := requestid.New()

		c.Set("request_id", id)
		c.Header("X-Request-ID", id)

		ctx := requestid.WithContext(
			c.Request.Context(),
			id,
		)

		// Create logger containing Request ID
		requestLogger := log.With("request_id", id)

		// Store request logger in context
		ctx = logger.WithContext(ctx, requestLogger)

		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}
