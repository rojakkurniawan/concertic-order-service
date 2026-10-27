package restapi

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const _readinessTimeout = time.Second

// HealthChecker verifies whether a required service dependency is available.
type HealthChecker interface {
	Ping(context.Context) error
}

func liveness(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func readiness(checkers ...HealthChecker) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		pingCtx, cancel := context.WithTimeout(ctx.Request.Context(), _readinessTimeout)
		defer cancel()

		for _, checker := range checkers {
			if err := checker.Ping(pingCtx); err != nil {
				ctx.Status(http.StatusServiceUnavailable)
				return
			}
		}

		ctx.Status(http.StatusOK)
	}
}
