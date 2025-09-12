package middlewares

import (
	"time"

	"github.com/rs/zerolog"

	"base/modules/context"
	"base/modules/monitoring"
)

func MonitoringMiddleware() func(ctx *context.ApiContext) {
	return func(ctx *context.ApiContext) {
		start := time.Now()

		logger := monitoring.GetLogger()
		logger.Info().
			Str("method", ctx.Request.Method).
			Str("path", ctx.Request.URL.Path).
			Str("user_agent", ctx.Request.UserAgent()).
			Str("remote_addr", ctx.ClientIP()).
			Msg("HTTP request started")

		ctx.Next()

		duration := time.Since(start)
		status := ctx.Writer.Status()

		var logEvent *zerolog.Event
		if status >= 500 {
			logEvent = logger.Error()
		} else if status >= 400 {
			logEvent = logger.Warn()
		} else {
			logEvent = logger.Info()
		}

		logEvent.
			Str("method", ctx.Request.Method).
			Str("path", ctx.Request.URL.Path).
			Int("status", status).
			Int("response_size", ctx.Writer.Size()).
			Dur("duration", duration).
			Msg("HTTP request completed")
	}
}
