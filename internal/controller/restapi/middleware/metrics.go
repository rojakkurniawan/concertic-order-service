package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	appmetrics "github.com/rojakkurniawan/concertic-order-service/pkg/metrics"
)

// Metrics records HTTP request metrics.
func Metrics(m *appmetrics.Metrics) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		startedAt := time.Now()

		m.RequestStarted()
		ctx.Next()

		route := ctx.FullPath()
		if route == "" {
			route = "unmatched"
		}

		m.RequestFinished(ctx.Request.Method, route, ctx.Writer.Status(), time.Since(startedAt))
	}
}
