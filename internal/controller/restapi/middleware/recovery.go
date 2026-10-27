package middleware

import (
	"fmt"
	"io"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"github.com/rojakkurniawan/concertic-order-service/internal/controller/restapi/v1/response"
	"github.com/rojakkurniawan/concertic-order-service/pkg/logger"
)

func logPanic(l logger.Interface) gin.RecoveryFunc {
	return func(ctx *gin.Context, recovered any) {
		err := fmt.Errorf("%s %s: panic recovered: %v\n%s", ctx.Request.Method, ctx.Request.URL.Path, recovered, debug.Stack())

		l.Error(err, "middleware.logPanic: panic recovered")

		ctx.AbortWithStatusJSON(http.StatusInternalServerError, response.NewError(response.CodeInternalError, "internal server error"))
	}
}

// Recovery creates middleware that logs panics and returns a structured API error.
func Recovery(l logger.Interface) gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(io.Discard, logPanic(l))
}
